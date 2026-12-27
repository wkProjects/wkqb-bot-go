package main

import (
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
