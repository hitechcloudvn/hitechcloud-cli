// Package api is a small HTTP client for the HiTechCloud User API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Preset base URLs for the User API.
const (
	ProductionURL = "https://api.hitechcloud.vn/api"
	OTEURL        = "https://ote.hitechcloud.vn/api"
	LegacyURL     = "https://api.hitechcloud.vn/api"
)

// Presets maps environment names accepted by --env to base URLs.
var Presets = map[string]string{
	"production": ProductionURL,
	"prod":       ProductionURL,
	"ote":        OTEURL,
	"sandbox":    OTEURL,
	"legacy":     LegacyURL,
	"my":         LegacyURL,
}

// ResolvePreset returns the base URL for a preset name.
func ResolvePreset(name string) (string, error) {
	u, ok := Presets[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return "", fmt.Errorf("unknown environment %q (use production, ote or legacy)", name)
	}
	return u, nil
}

// RefreshFunc is called when a request fails with 401. It should obtain a new
// bearer token and return it; returning an error stops the retry.
type RefreshFunc func(ctx context.Context, c *Client) (string, error)

// Client calls the User API.
type Client struct {
	BaseURL    string
	Token      string
	UserAgent  string
	HTTPClient *http.Client
	// MaxRetries is the number of extra attempts for idempotent requests
	// that fail with 429 or 503.
	MaxRetries int
	// MaxRetryWait caps a single wait between retries.
	MaxRetryWait time.Duration
	// Debug, when non-nil, receives a redacted trace of each request.
	Debug io.Writer
	// OnUnauthorized, when set, is used once to refresh an expired token.
	OnUnauthorized RefreshFunc

	sleep func(context.Context, time.Duration) error
}

// New returns a client with sensible defaults.
func New(baseURL, token, userAgent string) *Client {
	return &Client{
		BaseURL:      strings.TrimRight(baseURL, "/"),
		Token:        token,
		UserAgent:    userAgent,
		HTTPClient:   &http.Client{Timeout: 60 * time.Second},
		MaxRetries:   3,
		MaxRetryWait: 30 * time.Second,
	}
}

// Request describes one API call.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	// Body is marshalled to JSON when it is not nil. A json.RawMessage or
	// []byte is sent as-is.
	Body any
	// NoAuth skips the Authorization header (used by /login and /token).
	NoAuth bool
}

// Response is a raw API response.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSON decodes the response body into v.
func (r *Response) JSON(v any) error {
	if len(bytes.TrimSpace(r.Body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(r.Body, v); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// Do performs the request. Non-2xx statuses are returned as *Error.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	resp, err := c.doRetry(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Status == http.StatusUnauthorized && !req.NoAuth && c.OnUnauthorized != nil {
		tok, rerr := c.OnUnauthorized(ctx, c)
		if rerr == nil && tok != "" {
			c.Token = tok
			resp, err = c.doRetry(ctx, req)
			if err != nil {
				return nil, err
			}
		}
	}
	if resp.Status < 200 || resp.Status > 299 {
		return resp, newError(resp)
	}
	return resp, nil
}

// Get is a convenience wrapper that decodes JSON into a generic value.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (any, error) {
	return c.Call(ctx, Request{Method: http.MethodGet, Path: path, Query: query})
}

// Call performs a request and decodes a JSON body into a generic value.
func (c *Client) Call(ctx context.Context, req Request) (any, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	var out any
	if err := resp.JSON(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func idempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func (c *Client) doRetry(ctx context.Context, req Request) (*Response, error) {
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	var body []byte
	if req.Body != nil {
		switch b := req.Body.(type) {
		case json.RawMessage:
			body = b
		case []byte:
			body = b
		default:
			var err error
			body, err = json.Marshal(b)
			if err != nil {
				return nil, fmt.Errorf("encode request body: %w", err)
			}
		}
	}
	retries := 0
	if idempotent(method) {
		retries = c.MaxRetries
	}
	for attempt := 0; ; attempt++ {
		resp, err := c.once(ctx, method, req, body)
		if err != nil {
			return nil, err
		}
		retryable := resp.Status == http.StatusTooManyRequests || resp.Status == http.StatusServiceUnavailable
		if !retryable || attempt >= retries {
			return resp, nil
		}
		wait := c.backoff(attempt, resp.Header.Get("Retry-After"))
		c.debugf("<- %d, retrying in %s (attempt %d/%d)\n", resp.Status, wait, attempt+1, retries)
		if err := c.doSleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}

func (c *Client) doSleep(ctx context.Context, d time.Duration) error {
	if c.sleep != nil {
		return c.sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// backoff honours Retry-After (seconds or HTTP date), otherwise uses
// exponential backoff with full jitter.
func (c *Client) backoff(attempt int, retryAfter string) time.Duration {
	maxWait := c.MaxRetryWait
	if maxWait <= 0 {
		maxWait = 30 * time.Second
	}
	if d, ok := parseRetryAfter(retryAfter, time.Now()); ok {
		return min(d, maxWait)
	}
	base := time.Duration(500*(1<<attempt)) * time.Millisecond
	base = min(base, maxWait)
	return base/2 + time.Duration(rand.Int64N(int64(base/2)+1))
}

func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

func (c *Client) buildURL(req Request) (string, error) {
	if c.BaseURL == "" {
		return "", errors.New("API base URL is empty")
	}
	p := req.Path
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u, err := url.Parse(c.BaseURL + p)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if len(req.Query) > 0 {
		q := u.Query()
		for k, vs := range req.Query {
			for _, v := range vs {
				q.Add(k, v)
			}
		}
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (c *Client) once(ctx context.Context, method string, req Request, body []byte) (*Response, error) {
	u, err := c.buildURL(req)
	if err != nil {
		return nil, err
	}
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	hr, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	hr.Header.Set("Accept", "application/json")
	if body != nil {
		hr.Header.Set("Content-Type", "application/json")
	}
	if c.UserAgent != "" {
		hr.Header.Set("User-Agent", c.UserAgent)
	}
	if c.Token != "" && !req.NoAuth {
		hr.Header.Set("Authorization", "Bearer "+c.Token)
	}
	c.debugf("-> %s %s\n", method, redactURL(u))
	for _, k := range []string{"Authorization", "Content-Type", "User-Agent"} {
		if v := hr.Header.Get(k); v != "" {
			c.debugf("   %s: %s\n", k, RedactHeader(k, v))
		}
	}
	if body != nil {
		c.debugf("   body: %s\n", RedactJSON(body))
	}
	hc := c.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}
	start := time.Now()
	res, err := hc.Do(hr)
	if err != nil {
		// *url.Error embeds the full URL (which may hold a refresh token);
		// keep only the cause and report the redacted URL separately.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, &NetworkError{URL: redactURL(u), Err: err}
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, &NetworkError{URL: redactURL(u), Err: err}
	}
	c.debugf("<- %d %s (%s, %d bytes)\n", res.StatusCode, http.StatusText(res.StatusCode), time.Since(start).Round(time.Millisecond), len(data))
	if c.Debug != nil && len(data) > 0 {
		c.debugf("   body: %s\n", truncate(RedactJSON(data), 2000))
	}
	return &Response{Status: res.StatusCode, Header: res.Header, Body: data}, nil
}

func (c *Client) debugf(format string, a ...any) {
	if c.Debug != nil {
		fmt.Fprintf(c.Debug, format, a...)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(truncated)"
}

func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.User = nil
	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			if sensitiveKey.MatchString(k) {
				q.Set(k, mask)
			}
		}
		u.RawQuery = q.Encode()
	}
	return u.String()
}
