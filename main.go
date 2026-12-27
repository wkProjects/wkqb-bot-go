package main

import (
	"log/slog"
	"os"
)

func main() {
	level := parseLogLevel(os.Getenv("LOGLEVEL"))
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))

	cfg, err := loadConfig(os.Getenv("WKQB_CONFIG_FILE"))
	if err != nil {
		slog.Error("config loading failed", "err", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "id", cfg.BotID)
}
