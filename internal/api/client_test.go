package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testToken = "hbuat_fake-api-test"

func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New(srv.URL, testToken, "hitechcloud-cli/test")
	var waits []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		return nil
	}
	return c, &waits
}

func TestAuthHeaderAndUserAgent(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "hitechcloud-cli/test" {
			t.Errorf("User-Agent = %q", got)
		}
		if r.URL.Path != "/details" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"client":{"id":"1"}}`))
	})
	v, err := c.Get(context.Background(), "details", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.(map[string]any)["client"] == nil {
		t.Fatalf("unexpected body %v", v)
	}
}

func TestRetryOn429HonoursRetryAfter(t *testing.T) {
	var n atomic.Int32
	c, waits := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) < 3 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	if _, err := c.Get(context.Background(), "/service", nil); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 3 {
		t.Fatalf("attempts = %d, want 3", n.Load())
	}
	if len(*waits) != 2 || (*waits)[0] != 2*time.Second {
		t.Fatalf("waits = %v", *waits)
	}
}

func TestRetryExhaustedReturnsError(t *testing.T) {
	var n atomic.Int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	_, err := c.Get(context.Background(), "/service", nil)
	if !IsStatus(err, http.StatusServiceUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if n.Load() != 4 {
		t.Fatalf("attempts = %d, want 4", n.Load())
	}
}

func TestNoRetryForPost(t *testing.T) {
	var n atomic.Int32
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	})
	_, err := c.Call(context.Background(), Request{Method: http.MethodPost, Path: "/tickets", Body: map[string]string{"a": "b"}})
	if !IsStatus(err, http.StatusTooManyRequests) || n.Load() != 1 {
		t.Fatalf("err=%v attempts=%d", err, n.Load())
	}
}

func TestErrorMessageExtraction(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":["invalid_domain"]}`))
	})
	_, err := c.Get(context.Background(), "/domain/x", nil)
	var ae *Error
	if !errors.As(err, &ae) || ae.Message != "invalid_domain" {
		t.Fatalf("err = %v", err)
	}
}

func TestDebugNeverPrintsToken(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"token":"eyJhbGciOiJIUzI1NiJ9.payload.sig","refresh":"r-secret-value"}`))
	})
	var buf bytes.Buffer
	c.Debug = &buf
	_, err := c.Call(context.Background(), Request{
		Method: http.MethodPost, Path: "/token", NoAuth: false,
		Query: map[string][]string{"refresh_token": {"r-secret-value"}},
		Body:  map[string]string{"password": "p@ss", "username": "u"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, secret := range []string{testToken, "p@ss", "r-secret-value", "eyJhbGci"} {
		if strings.Contains(out, secret) {
			t.Fatalf("debug output leaks %q:\n%s", secret, out)
		}
	}
	if !strings.Contains(out, "Bearer ***REDACTED***") {
		t.Fatalf("expected redacted header, got:\n%s", out)
	}
}

func TestRefreshOn401(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fresh" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	calls := 0
	c.OnUnauthorized = func(context.Context, *Client) (string, error) {
		calls++
		return "fresh", nil
	}
	if _, err := c.Get(context.Background(), "/details", nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || c.Token != "fresh" {
		t.Fatalf("calls=%d token=%q", calls, c.Token)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter("5", now); !ok || d != 5*time.Second {
		t.Fatalf("seconds: %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(10*time.Second).Format(http.TimeFormat), now); !ok || d != 10*time.Second {
		t.Fatalf("date: %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("soon", now); ok {
		t.Fatal("garbage accepted")
	}
}

func TestBackoffCapped(t *testing.T) {
	c := New("http://x", "", "")
	c.MaxRetryWait = 3 * time.Second
	if d := c.backoff(0, "120"); d != 3*time.Second {
		t.Fatalf("capped = %v", d)
	}
	if d := c.backoff(10, ""); d > 3*time.Second {
		t.Fatalf("exp backoff = %v", d)
	}
}

func TestNetworkErrorDoesNotLeakQuery(t *testing.T) {
	c := New("http://127.0.0.1:1", "", "")
	c.HTTPClient.Timeout = time.Second
	_, err := c.Do(context.Background(), Request{Method: http.MethodPost, Path: "/token", Query: map[string][]string{"refresh_token": {"leak-me"}}})
	var ne *NetworkError
	if !errors.As(err, &ne) {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), "leak-me") {
		t.Fatalf("error leaks refresh token: %v", err)
	}
}
