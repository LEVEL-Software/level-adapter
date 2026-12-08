package http_infra

import (
	"go.uber.org/zap"
	"level-adapter/api"
	"level-adapter/pkg/events"
	"net/http"
)

func handlerSpec(w http.ResponseWriter, format string, logger *zap.Logger) {
	received, failed, sent := events.SSA_2, events.SSA_3, events.SSA_5
	if format == "yaml" {
		received, failed, sent = events.SSA_6, events.SSA_7, events.SSA_8
	}
	logger.Log(received.GetLogLevel(), received.Message, zap.Reflect("event", received))
	content, err := api.Specs.ReadFile("openapi." + format)
	if err != nil {
		logger.Log(failed.GetLogLevel(), failed.Message, zap.Reflect("event", failed))
		http.Error(w, "internal error", 500)
		return
	}
	w.Header().Set("API-Version", "4.1.0")
	if format == "json" {
		w.Header().Set("Content-Type", "application/json")
	} else {
		w.Header().Set("Content-Type", "application/yaml")
	}
	if _, err := w.Write(content); err != nil {
		event := events.SSA_4
		logger.Log(event.GetLogLevel(), event.Message, zap.Reflect("event", event))
		return
	}
	logger.Log(sent.GetLogLevel(), sent.Message, zap.Reflect("event", sent))
}
