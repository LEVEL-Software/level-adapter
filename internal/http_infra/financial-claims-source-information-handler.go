package http_infra

import (
	"encoding/json"
	"go.uber.org/zap"
	"io"
	"level-adapter/pkg/events"
	"level-adapter/pkg/repositories"
	"net/http"
	"regexp"
)

var bsnPattern = regexp.MustCompile(`^[0-9]{9}$`)

func handlerFcsi(w http.ResponseWriter, r *http.Request, source *repositories.SourceSystemClient, logger *zap.Logger) {
	event := events.SSA_10
	logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	var identity struct {
		BSN string `json:"bsn"`
	}
	if err != nil || json.Unmarshal(body, &identity) != nil || !bsnPattern.MatchString(identity.BSN) {
		event = events.SSA_11
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	response, err := source.Claims(r.Context(), body)
	if err != nil {
		event = events.SSA_14
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		event = events.SSA_14
		logger.Log(event.GetLogLevel(), event.Message, zap.Int("status", response.StatusCode), zap.Reflect("event", event))
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(response.StatusCode)
	if _, err := io.Copy(w, response.Body); err != nil {
		event = events.SSA_4
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
		return
	}
	event = events.SSA_13
	logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
}

func handlerHealth(w http.ResponseWriter, r *http.Request, source *repositories.SourceSystemClient, logger *zap.Logger) {
	response, err := source.Health(r.Context())
	if err != nil {
		event := events.SSA_14
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	if contentType := response.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(response.StatusCode)
	if _, err := io.Copy(w, response.Body); err != nil {
		event := events.SSA_4
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
	}
}
