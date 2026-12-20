package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/logging"
)

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return logging.New(&buf, slog.LevelDebug), &buf
}

func TestHealthz(t *testing.T) {
	log, _ := newTestLogger()
	rec := httptest.NewRecorder()
	NewHandler(log).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	log, _ := newTestLogger()
	h := NewHandler(log)
	want := []string{
		"Content-Security-Policy", "Strict-Transport-Security", "X-Content-Type-Options",
		"Referrer-Policy", "Permissions-Policy", "Cross-Origin-Opener-Policy",
		"Cross-Origin-Resource-Policy", "Cache-Control", "X-Request-Id",
	}
	for _, path := range []string{"/healthz", "/does-not-exist"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		for _, name := range want {
			if rec.Header().Get(name) == "" {
				t.Errorf("%s: missing header %s", path, name)
			}
		}
	}
}

func TestRequestIDIgnoresClientValue(t *testing.T) {
	log, _ := newTestLogger()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-Id", "spoofed")
	rec := httptest.NewRecorder()
	NewHandler(log).ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-Id"); got == "spoofed" || len(got) != 32 {
		t.Errorf("X-Request-Id = %q, want a fresh 32-char server ID", got)
	}
}

func TestNotFoundUsesErrorContract(t *testing.T) {
	log, _ := newTestLogger()
	rec := httptest.NewRecorder()
	NewHandler(log).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	var body ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "not_found" || body.Error.TraceID != rec.Header().Get("X-Request-Id") {
		t.Errorf("body = %+v", body)
	}
}

func TestPanicReturnsGenericErrorAndLogsDetail(t *testing.T) {
	log, logs := newTestLogger()
	const secret = "db password is hunter2"
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(errors.New(secret))
	}), RequestID, Recover(log))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Error("internal detail leaked to the client")
	}
	traceID := rec.Header().Get("X-Request-Id")
	if !strings.Contains(rec.Body.String(), traceID) {
		t.Error("response does not carry the trace ID")
	}
	if !strings.Contains(logs.String(), secret) || !strings.Contains(logs.String(), traceID) {
		t.Error("log must hold the detail and the trace ID")
	}
}

func TestLimitBody(t *testing.T) {
	h := LimitBody(8)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		}
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader("more than eight bytes")))

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", rec.Code)
	}
}
