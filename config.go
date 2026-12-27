package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

const defaultCommandSign = "!"

type config struct {
	BotID       string `json:"bot_id"`
	CommandSign string `json:"command_sign"`
}

func loadConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("read config: %w", err)
	}
	return parseConfig(data)
}

func parseConfig(data []byte) (config, error) {
	cfg := config{CommandSign: defaultCommandSign}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("parse config: %w", err)
	}
	cfg.CommandSign = normalizeCommandSign(cfg.CommandSign)
	return cfg, nil
}

// normalizeCommandSign trims sign and falls back to the default if it is invalid.
func normalizeCommandSign(sign string) string {
	sign = strings.TrimSpace(sign)
	if !validCommandSign(sign) {
		return defaultCommandSign
	}
	return sign
}

// validCommandSign applies the same rules as wkqb-web.
func validCommandSign(sign string) bool {
	n := utf8.RuneCountInString(sign)
	return n >= 1 && n <= 5 && !strings.HasPrefix(sign, "/") && !strings.ContainsFunc(sign, unicode.IsSpace)
}
