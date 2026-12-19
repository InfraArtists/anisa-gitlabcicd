package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	healthHandler(rec, httptest.NewRequest("GET", "/health", nil))

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestHelloShowsVersion(t *testing.T) {
	version = "v9.9.9"
	rec := httptest.NewRecorder()
	helloHandler(rec, httptest.NewRequest("GET", "/", nil))

	if !strings.Contains(rec.Body.String(), "version=v9.9.9") {
		t.Fatalf("version missing in response: %q", rec.Body.String())
	}
}

func TestInfoShowsCommit(t *testing.T) {
	commit = "abc1234"
	rec := httptest.NewRecorder()
	infoHandler(rec, httptest.NewRequest("GET", "/info", nil))

	if !strings.Contains(rec.Body.String(), "abc1234") {
		t.Fatalf("commit missing in response: %q", rec.Body.String())
	}
}
