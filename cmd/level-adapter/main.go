package main

import (
	"errors"
	"flag"
	"fmt"
	"go.uber.org/zap"
	"level-adapter/internal/http_infra"
	"level-adapter/pkg/events"
	"level-adapter/pkg/repositories"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	source := flag.String("source-system-url", os.Getenv("SOURCE_SYSTEM_URL"), "Source API base URL")
	omgevingsnaam := flag.String("omgeving-naam", os.Getenv("OMGEVING_NAAM"), "Omgevingsnaam")
	gemeentecode := flag.String("gemeente-code", os.Getenv("GEMEENTE_CODE"), "Gemeentecode")
	address := flag.String("listen-address", envOrDefault("LISTEN_ADDRESS", "0.0.0.0:80"), "HTTP listen address")
	logLevel := flag.String("log-level", envOrDefault("LOG_LEVEL", "info"), "Log level: debug, info or warn")
	logType := flag.String("log-type", envOrDefault("LOG_TYPE", "live"), "Log format: live or local")
	claimsTimeout := flag.String("claims-timeout", envOrDefault("CLAIMS_TIMEOUT", "20s"), "Timeout for financial claims requests")
	healthTimeout := flag.String("health-timeout", envOrDefault("HEALTH_TIMEOUT", "10s"), "Timeout for source health checks")
	flag.Parse()
	if *logLevel != "debug" && *logLevel != "info" && *logLevel != "warn" {
		log.Fatal("LOG_LEVEL must be debug, info or warn")
	}
	if *logType != "live" && *logType != "local" {
		log.Fatal("LOG_TYPE must be live or local")
	}
	logOptions := LogOptions{LogType: *logType, LogLevel: *logLevel}
	config := logOptions.ZapConfig()
	logger, err := config.Build()
	if err != nil {
		log.Fatal("failed to initialize logger")
	}
	defer logger.Sync()
	claimsDuration, err := time.ParseDuration(*claimsTimeout)
	if err != nil || claimsDuration <= 0 {
		log.Fatal("CLAIMS_TIMEOUT must be a positive duration, for example 20s")
	}
	healthDuration, err := time.ParseDuration(*healthTimeout)
	if err != nil || healthDuration <= 0 {
		log.Fatal("HEALTH_TIMEOUT must be a positive duration, for example 10s")
	}
	client, err := repositories.NewSourceSystemClient(*source, *omgevingsnaam, *gemeentecode, os.Getenv("SOURCE_API_KEY"), claimsDuration, healthDuration)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *address, Handler: http_infra.NewRouter(logger, client), ReadHeaderTimeout: 3 * time.Second}
	event := events.SSA_1
	logger.Log(event.GetLogLevel(), event.Message, zap.String("listenAddress", *address), zap.Reflect("event", event))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		event = events.SSA_9
		logger.Log(event.GetLogLevel(), event.Message, zap.String("error", fmt.Sprint(err)), zap.Reflect("event", event))
		os.Exit(1)
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
