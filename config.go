package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func fetchConfig(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "wkQB 6.0 (https://wkqb.de)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return body, nil
}
