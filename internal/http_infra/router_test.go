package http_infra

import (
	"encoding/json"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"io"
	"level-adapter/pkg/repositories"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRoutes(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("ApiKey") != "test-api-key" {
			t.Error("source request missing ApiKey header")
		}
		if r.Header.Get("Omgeving-Naam") != "test" {
			t.Error("source request missing Omgeving-Naam header")
		}
		switch r.URL.EscapedPath() {
		case "/123/mijnbetaaloverzicht/v4/financial_claims_source_information":
			if r.Method != http.MethodPost {
				t.Errorf("method: %s", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"type":"example","extra":"preserved"}`)
		case "/123/mijnbetaaloverzicht/health":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"status":"error"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	client, err := repositories.NewSourceSystemClient(upstream.URL, "test", "123", "test-api-key", time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	core, observed := observer.New(zap.DebugLevel)
	router := NewRouter(zap.New(core), client)
	cases := []struct {
		method, path, body string
		status             int
		response           string
	}{
		{"POST", "/v4/financial_claims_source_information", `{"bsn":"123456789"}`, 200, `{"type":"example","extra":"preserved"}`},
		{"POST", "/v4/financial_claims_source_information", `{"bsn":"x123456789"}`, 400, "bad request\n"},
		{"POST", "/v4/financial_claims_source_information", `no json`, 400, "bad request\n"},
		{"GET", "/health/check", "", 503, `{"status":"error"}`},
		{"GET", "/health", "", 200, `{"status":"ok"}`},
	}
	for _, tc := range cases {
		t.Run(tc.body+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.status || w.Body.String() != tc.response {
				t.Fatalf("got %d %q, want %d %q", w.Code, w.Body.String(), tc.status, tc.response)
			}
		})
	}
	if calls != 2 {
		t.Fatalf("source called %d times, want 2", calls)
	}
	for _, path := range []string{"/v4/openapi.json", "/v4/openapi.yaml"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Errorf("%s: %d", path, w.Code)
		}
		if strings.HasSuffix(path, ".json") && !json.Valid(w.Body.Bytes()) {
			t.Error("invalid OpenAPI JSON")
		}
	}
	if observed.FilterMessage("request for financial claim source information received").Len() == 0 || observed.FilterMessage("sent response with financial claim source information").Len() == 0 {
		t.Error("demo events are missing")
	}
	for _, entry := range observed.All() {
		if strings.Contains(entry.Message, "test-api-key") || strings.Contains(entry.Message, "123456789") {
			t.Error("sensitive value in log message")
		}
	}
	upstream.Close()
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/health/check", nil))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("unavailable source health: got %d", w.Code)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("liveness with unavailable source: got %d", w.Code)
	}
}
