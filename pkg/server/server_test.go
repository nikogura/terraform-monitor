package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthzEndpoint(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handleHealthz(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json")
	}

	var body map[string]string

	decodeErr := json.NewDecoder(resp.Body).Decode(&body)
	if decodeErr != nil {
		t.Fatalf("decoding response body: %v", decodeErr)
	}

	status, ok := body["status"]
	if !ok {
		t.Fatal("response missing 'status' field")
	}

	if status != "ok" {
		t.Errorf("status = %q, want %q", status, "ok")
	}
}

func TestNewServer(t *testing.T) {
	t.Parallel()

	srv := NewServer(":0")
	if srv == nil {
		t.Fatal("NewServer returned nil")
	}

	if srv.httpServer == nil {
		t.Fatal("httpServer is nil")
	}
}

func TestMetricsEndpoint(t *testing.T) {
	t.Parallel()

	srv := NewServer(":0")

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}
