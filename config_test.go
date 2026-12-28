package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	got, err := parseConfig([]byte(`{"bot_id": "abc", "command_sign": "?"}`))
	if err != nil {
		t.Fatalf("Error parsing configuration: %v", err)
	}

	want := config{
		BotID:       "abc",
		CommandSign: "?",
	}
	if got != want {
		t.Errorf("parseConfig = %+v, want %+v", got, want)
	}
}

func TestParseConfigInvalidJSON(t *testing.T) {
	_, err := parseConfig([]byte(`{"bot_id": "abc"`))
	if err == nil {
		t.Fatalf("No error parsing configuration!")
	}
}

func TestParseConfigMissingCommandSign(t *testing.T) {
	got, err := parseConfig([]byte(`{"bot_id": "abc"}`))
	if err != nil {
		t.Fatalf("Error parsing configuration: %v", err)
	}

	if got.CommandSign != "!" {
		t.Errorf("CommandSign = %q, want %q", got.CommandSign, "!")
	}
}

func TestParseConfigEmptyCommandSign(t *testing.T) {
	got, err := parseConfig([]byte(`{"command_sign": ""}`))
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}

	if got.CommandSign != "!" {
		t.Errorf("CommandSign = %q, want %q", got.CommandSign, "!")
	}
}

func TestNormalizeCommandSign(t *testing.T) {
	tests := []struct {
		sign     string
		wantSign string
	}{
		{"!", "!"},
		{"?", "?"},
		{"", "!"},
		{" !", "!"},
		{"! ", "!"},
		{" ", "!"},
		{"§", "§"},
		{"Q", "Q"},
		{"bot!", "bot!"},
		{"toolong", "!"},
		{"/", "!"},
		{"a b", "!"},
	}

	for _, tt := range tests {
		t.Run(tt.sign+" -> "+tt.wantSign, func(t *testing.T) {
			got := normalizeCommandSign(tt.sign)

			if got != tt.wantSign {
				t.Errorf("CommandSign = %q, want %q", got, tt.wantSign)
			}
		})
	}
}

func TestFetchConfig(t *testing.T) {
	want := `{"bot_id": "abc", "command_sign": "?"}`
	wantUserAgent := "wkQB 6.0 (https://wkqb.de)"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != wantUserAgent {
			t.Errorf("UserAgent = %q, want %q", got, wantUserAgent)
		}

		io.WriteString(w, want)
	}))
	defer srv.Close()

	got, err := fetchConfig(t.Context(), srv.URL)
	if err != nil {
		t.Fatalf("fetchConfig: %v", err)
	}

	if string(got) != want {
		t.Errorf("fetchConfig = %q, want %q", got, want)
	}
}

func TestFetchConfigNotFound(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	got, err := fetchConfig(t.Context(), srv.URL)
	if err == nil {
		t.Fatalf("fetchConfig = %q, want an error", got)
	}

	if !strings.Contains(err.Error(), "404") {
		t.Errorf("fetchConfig error = %q, want it to contain %q", err, "404")
	}
}

func TestFetchConfigContextCancelled(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := fetchConfig(ctx, srv.URL)
	if err == nil {
		t.Fatalf("fetchConfig = %q, want an error", got)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("fetchConfig error = %q, want it to be %q", err, context.Canceled)
	}
}

func TestLoadConfigFile(t *testing.T) {
	want := config{
		BotID:       "test",
		CommandSign: "?",
	}

	configFile := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(configFile, []byte(`{"bot_id": "test", "command_sign": "?"}`), 0o644)
	if err != nil {
		t.Fatalf("failed to write config.json: %v", err)
	}

	got, err := loadConfig(t.Context(), configFile, "")
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if got != want {
		t.Errorf("loadConfig = %+v, want %+v", got, want)
	}
}

func TestLoadConfigURL(t *testing.T) {
	want := config{
		BotID:       "urltest",
		CommandSign: "?",
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"bot_id": "urltest", "command_sign": "?"}`)
	}))
	defer srv.Close()

	got, err := loadConfig(t.Context(), "", srv.URL)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if got != want {
		t.Errorf("loadConfig = %+v, want %+v", got, want)
	}
}

func TestLoadConfigBoth(t *testing.T) {
	want := config{
		BotID:       "test",
		CommandSign: "?",
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"bot_id": "urltest", "command_sign": "§"}`)
	}))
	defer srv.Close()

	configFile := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(configFile, []byte(`{"bot_id": "test", "command_sign": "?"}`), 0o644)
	if err != nil {
		t.Fatalf("failed to write config.json: %v", err)
	}

	got, err := loadConfig(t.Context(), configFile, srv.URL)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if got != want {
		t.Errorf("loadConfig = %+v, want %+v", got, want)
	}
}

func TestLoadConfigNone(t *testing.T) {
	wantErrFile := "WKQB_CONFIG_FILE"
	wantErrURL := "WKQB_CONFIG_URL"
	got, err := loadConfig(t.Context(), "", "")
	if err == nil {
		t.Fatalf("loadConfig = %q, want an error", got)
	}
	if !strings.Contains(err.Error(), wantErrFile) || !strings.Contains(err.Error(), wantErrURL) {
		t.Errorf("loadConfig error = %q, want it to contain %q and %q", err, wantErrFile, wantErrURL)
	}
}
