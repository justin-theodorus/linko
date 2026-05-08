package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func Test_requestLogger(t *testing.T) {
	logBuffer := &bytes.Buffer{}

	logger := slog.New(slog.NewTextHandler(logBuffer, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Time(slog.TimeKey, time.Date(2023, 10, 1, 12, 34, 57, 0, time.UTC))
			}
			return a
		},
	}))

	requestLoggerMiddleware := requestLogger(logger)
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	loggedHandler := requestLoggerMiddleware(dummyHandler)

	req := httptest.NewRequest("GET", "http://lin.ko/api/stats", nil)
	rr := httptest.NewRecorder()
	loggedHandler.ServeHTTP(rr, req)

	const expectedStatusCode = http.StatusOK

	log := logBuffer.String()
	if !contains(log, `client_ip=192.0.2.x:1234`) {
		t.Errorf("log output missing redacted IP: got %q", log)
	}
	if !contains(log, `method=GET`) {
		t.Errorf("log output missing method: got %q", log)
	}
	if !contains(log, `path=/api/stats`) {
		t.Errorf("log output missing path: got %q", log)
	}
	if got := rr.Code; got != expectedStatusCode {
		t.Errorf("status code mismatch: got %d, want %d", got, expectedStatusCode)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
