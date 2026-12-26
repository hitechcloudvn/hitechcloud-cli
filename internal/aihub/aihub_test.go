package aihub

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k" || r.URL.Path != "/chat/completions" {
			t.Errorf("bad request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"Xin \"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"chao\"}}]}\n\ndata: [DONE]\n\n"))
	}))
	defer srv.Close()
	var out bytes.Buffer
	if err := New(srv.URL, "k", "ua").Chat(context.Background(), "m", []Message{{Role: "user", Content: "hi"}}, true, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Xin chao\n" {
		t.Fatalf("out = %q", out.String())
	}
}

func TestConnectionRefusedIsUnavailable(t *testing.T) {
	_, err := New("http://127.0.0.1:1", "k", "ua").Models(context.Background())
	var ue *UnavailableError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v", err)
	}
}
