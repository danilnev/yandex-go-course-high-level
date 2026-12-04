package main

import (
	"log/slog"
	"os"
)

func LogHTTPRequest(logger *slog.Logger, method, path string, status int, durationMs int64) {
	logger.Info(
		"method path status durationMS",
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Int64("duration_ms", durationMs),
	)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdin, nil))
	LogHTTPRequest(logger, "POST", "www.google.com", 404, 527)
}
