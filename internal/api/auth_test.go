package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestLoginSuccess(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("login must not send Authorization")
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["username"] != "u@example.com" || body["password"] != "pw" {
			t.Errorf("body = %v", body)
		}
		_, _ = w.Write([]byte(`{"token":"jwt","refresh":"rt"}`))
	})
	res, err := c.Login(context.Background(), "u@example.com", "pw", "", "")
	if err != nil || res.Token != "jwt" || res.Refresh != "rt" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestLoginMFAFlow(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["code"] == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":["2fa_required"]}`))
			return
		}
		if body["code"] != "123456" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"token":"jwt2","refresh":"rt2"}`))
	})
	c.Token = ""
	res, err := c.Login(context.Background(), "u", "p", "", "")
	if !errors.Is(err, ErrMFARequired) || res == nil || !res.MFARequired {
		t.Fatalf("expected MFA challenge, res=%+v err=%v", res, err)
	}
	res, err = c.Login(context.Background(), "u", "p", "123456", res.MFAToken)
	if err != nil || res.Token != "jwt2" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":["invalid_credentials"]}`))
	})
	_, err := c.Login(context.Background(), "u", "bad", "", "")
	if !IsStatus(err, http.StatusUnauthorized) {
		t.Fatalf("err = %v", err)
	}
}

func TestRefreshToken(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" || r.URL.Query().Get("refresh_token") != "old" {
			t.Errorf("unexpected request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"token":"new","refresh":"new-rt"}`))
	})
	tok, rt, err := c.RefreshToken(context.Background(), "old")
	if err != nil || tok != "new" || rt != "new-rt" {
		t.Fatalf("tok=%q rt=%q err=%v", tok, rt, err)
	}
}
