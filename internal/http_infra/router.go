package http_infra

import (
	"go.uber.org/zap"
	"level-adapter/pkg/repositories"
	"net/http"
)

func NewRouter(logger *zap.Logger, source *repositories.SourceSystemClient) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /health/check", func(w http.ResponseWriter, r *http.Request) { handlerHealth(w, r, source, logger) })
	mux.HandleFunc("POST /v4/financial_claims_source_information", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("API-Version", "4.1.0")
		handlerFcsi(w, r, source, logger)
	})
	mux.HandleFunc("GET /v4/openapi.json", func(w http.ResponseWriter, r *http.Request) { handlerSpec(w, "json", logger) })
	mux.HandleFunc("GET /v4/openapi.yaml", func(w http.ResponseWriter, r *http.Request) { handlerSpec(w, "yaml", logger) })
	return mux
}
