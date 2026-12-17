package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1112"`) ||
		!strings.Contains(rec.Body.String(), `"porta":11120`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndSummarize(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), `"total_minutes":410`) ||
		!strings.Contains(rec.Body.String(), `"symptom_days":2`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"entries":[{"date":"2026-12-16","minutes":60,"energy":8,"symptoms":""},{"date":"2026-12-17","minutes":50,"energy":8,"symptoms":"sore ankle (my note)"}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/summarize", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total_minutes":110`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/summarize", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/summarize", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET summarize should 405")
	}
}

func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1112") {
		t.Fatal("page")
	}
}
