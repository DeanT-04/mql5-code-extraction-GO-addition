package vision

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, baseURL string, timeout time.Duration) *Client {
	t.Helper()
	return NewClient(Config{BaseURL: baseURL, Model: "test-model", Timeout: timeout})
}

// jsonHandler returns a handler that serves a fixed status and body.
func jsonHandler(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestClientTranscribeSuccessStringContent(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK,
		`{"choices":[{"message":{"role":"assistant","content":"#property indicator_buffers 4"}}]}`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	got, err := c.Transcribe(context.Background(), []byte("png"), "image/png")
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if want := "#property indicator_buffers 4"; got != want {
		t.Errorf("Transcribe = %q, want %q", got, want)
	}
}

func TestClientTranscribeSuccessArrayContent(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK,
		`{"choices":[{"message":{"content":[{"type":"text","text":"#include <Trade/Trade.mqh>"},{"type":"text","text":"\n"}]}}]}`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	got, err := c.Transcribe(context.Background(), []byte("png"), "image/png")
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if want := "#include <Trade/Trade.mqh>\n"; got != want {
		t.Errorf("Transcribe = %q, want %q", got, want)
	}
}

func TestClientTranscribeEmptyContent(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK,
		`{"choices":[{"message":{"content":""}}]}`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	if _, err := c.Transcribe(context.Background(), []byte("png"), "image/png"); !errors.Is(err, ErrEmptyResponse) {
		t.Errorf("Transcribe error = %v, want ErrEmptyResponse", err)
	}
}

func TestClientTranscribeMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK, `not json at all`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	if _, err := c.Transcribe(context.Background(), []byte("png"), "image/png"); !errors.Is(err, ErrMalformedResponse) {
		t.Errorf("Transcribe error = %v, want ErrMalformedResponse", err)
	}
}

func TestClientTranscribeMissingChoices(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK, `{"choices":[]}`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	if _, err := c.Transcribe(context.Background(), []byte("png"), "image/png"); !errors.Is(err, ErrMalformedResponse) {
		t.Errorf("Transcribe error = %v, want ErrMalformedResponse", err)
	}
}

func TestClientTranscribeAPIError(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusOK, `{"error":{"message":"model not loaded"}}`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	_, err := c.Transcribe(context.Background(), []byte("png"), "image/png")
	if err == nil || !strings.Contains(err.Error(), "model not loaded") {
		t.Errorf("Transcribe error = %v, want it to surface the API error message", err)
	}
}

func TestClientTranscribeServerStatus(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(http.StatusInternalServerError, `oops`))
	defer srv.Close()

	c := testClient(t, srv.URL, 5*time.Second)
	_, err := c.Transcribe(context.Background(), []byte("png"), "image/png")
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("Transcribe error = %v, want HTTP 500", err)
	}
}

func TestClientTranscribeConnectionRefused(t *testing.T) {
	// Reserve a port, then close it so nothing is listening.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	c := testClient(t, "http://"+addr, 2*time.Second)
	if _, err := c.Transcribe(context.Background(), []byte("png"), "image/png"); err == nil {
		t.Fatal("Transcribe: expected connection failure")
	}
}

func TestClientEndpointJoinsPath(t *testing.T) {
	c := NewClient(Config{BaseURL: "http://127.0.0.1:8080/?x=1", Model: "m", Timeout: time.Second})
	got, err := c.endpoint()
	if err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	if want := "http://127.0.0.1:8080/v1/chat/completions"; got != want {
		t.Errorf("endpoint = %q, want %q", got, want)
	}
}

func TestClientEndpointRejectsNonHTTP(t *testing.T) {
	c := NewClient(Config{BaseURL: "ftp://127.0.0.1", Model: "m"})
	if _, err := c.endpoint(); err == nil {
		t.Fatal("endpoint: expected error for non-http scheme")
	}
}

func TestClientTranscribeTimeout(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		_, _ = w.Write([]byte(`{"choices":[]}`))
	})
	srv := httptest.NewServer(slow)
	defer srv.Close()

	c := testClient(t, srv.URL, 50*time.Millisecond)
	_, err := c.Transcribe(context.Background(), []byte("png"), "image/png")
	if err == nil {
		t.Fatal("Transcribe: expected timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Transcribe error = %v, want it to wrap context.DeadlineExceeded", err)
	}
}
