package main

import (
	"log/slog"
	"net/http"
	"os"
)

var logLevel slog.LevelVar

func init() {
	logLevel.Set(slog.LevelInfo)
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &logLevel,
	}))

	logger.Info("start home-kit gateway listen 0.0.0.0:8080")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		logger.Error("start home-kit gateway listen err: %v", err)
	}
}
