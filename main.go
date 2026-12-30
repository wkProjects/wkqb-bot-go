package main

import (
	"context"
	"log/slog"
	"os"
)

const (
	version   = "6.0"
	userAgent = "wkQB " + version + " (https://wkqb.de)"
)

func main() {
	level := parseLogLevel(os.Getenv("LOGLEVEL"))
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))

	cfg, err := loadConfig(context.Background(), os.Getenv("WKQB_CONFIG_FILE"), os.Getenv("WKQB_CONFIG_URL"))
	if err != nil {
		slog.Error("config loading failed", "err", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "id", cfg.BotID)
}
