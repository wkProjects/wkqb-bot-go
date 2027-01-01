package main

import (
	"strings"
	"testing"
)

func TestParseChatURL(t *testing.T) {
	tests := []struct {
		url  string
		want chatURL
	}{
		{"https://server1.webkicks.de/demo", chatURL{server: "https://server1.webkicks.de", cid: "demo"}},
		{"https://server1.webkicks.de/demo/", chatURL{server: "https://server1.webkicks.de", cid: "demo"}},
		{" https://server1.webkicks.de/demo/ ", chatURL{server: "https://server1.webkicks.de", cid: "demo"}},
		{" https://server1.webkicks.de/Demo/ ", chatURL{server: "https://server1.webkicks.de", cid: "demo"}},
		{"https://server3.webkicks.de/my-test_rocks", chatURL{server: "https://server3.webkicks.de", cid: "my-test_rocks"}},
		{"https://server3.webkicks.de/abc", chatURL{server: "https://server3.webkicks.de", cid: "abc"}},
		{"https://server3.webkicks.de/abcdefghijklmnopqrst", chatURL{server: "https://server3.webkicks.de", cid: "abcdefghijklmnopqrst"}},
		{"http://localhost:12345/test", chatURL{server: "http://localhost:12345", cid: "test"}},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got, err := parseChatURL(tt.url)
			if err != nil {
				t.Fatalf("parseChatURL() error = %+v", err)
			}
			if got != tt.want {
				t.Errorf("parseChatURL() got = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseChatURLInvalid(t *testing.T) {
	tests := []struct {
		url     string
		wantErr string
	}{
		{"", "empty chat URL"},
		{"server3.webkicks.de/mychat", "must use http or https"},
		{"https:///mychat", "empty host"},
		{"https://server3.webkicks.de/", "must match"},
		{"https://server3.webkicks.de/a/b", "must match"},
		{"https://server3.webkicks.de/foo/bar", "must match"},
		{"https://server3.webkicks.de/a", "must match"},
		{"https://server3.webkicks.de/ab", "must match"},
		{"https://server3.webkicks.de/abcdefghijklmnopqrstu", "must match"},
		{"https://server3.webkicks.de/abcdefghijkl$mnopqrstuvwxyz", "must match"},
		{"https://server3.webkicks.de/-test", "must match"},
		{"https://server3.webkicks.de/test_", "must match"},
		{"ftp://x/y", "must use http or https"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got, err := parseChatURL(tt.url)
			if err == nil {
				t.Fatalf("parseChatURL() = %q, want an error", got)
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("parseChatURL() error = %+v, wantErr %q", err, tt.wantErr)
			}
		})
	}
}

func TestURL(t *testing.T) {
	chat := chatURL{server: "https://server1.webkicks.de", cid: "demo"}
	want := "https://server1.webkicks.de/demo"
	got := chat.URL()
	if got != want {
		t.Errorf("URL() got = %q, want %q", got, want)
	}
}

func TestFromEnv(t *testing.T) {
	tests := []struct {
		url             string
		username        string
		password        string
		wantChatURL     chatURL
		wantCredentials credentials
	}{
		{"https://server3.webkicks.de/demo", "test", "test", chatURL{server: "https://server3.webkicks.de", cid: "demo"}, credentials{username: "test", password: "test"}},
		{" https://server3.webkicks.de/demo", " test ", "test ", chatURL{server: "https://server3.webkicks.de", cid: "demo"}, credentials{username: "test", password: "test "}},
	}

	for _, tt := range tests {
		t.Run(tt.url+", "+tt.username+", "+tt.password, func(t *testing.T) {
			t.Setenv("WK_CHATURL", tt.url)
			t.Setenv("WK_USERNAME", tt.username)
			t.Setenv("WK_PASSWORD", tt.password)
			gotChatURL, gotCredentials, err := fromEnv()
			if err != nil {
				t.Fatalf("fromEnv() error = %+v", err)
			}

			if gotChatURL != tt.wantChatURL {
				t.Errorf("fromEnv() gotChatURL = %+v, wantChatURL %+v", gotChatURL, tt.wantChatURL)
			}

			if gotCredentials != tt.wantCredentials {
				t.Errorf("fromEnv() gotCredentials = %+v, wantCredentials %+v", gotCredentials, tt.wantCredentials)
			}
		})
	}
}

func TestFromEnvInvalid(t *testing.T) {
	tests := []struct {
		url      string
		username string
		password string
		wantErr  string
	}{
		{"", "test", "test", "environment variables not set: WK_CHATURL"},
		{"", "", "test", "environment variables not set: WK_CHATURL, WK_USERNAME"},
		{"", "", "", "environment variables not set: WK_CHATURL, WK_USERNAME, WK_PASSWORD"},
		{"https://server3.webkicks.de/demo", "", "", "environment variables not set: WK_USERNAME, WK_PASSWORD"},
		{"https://server3.webkicks.de/demo", "test", "", "environment variables not set: WK_PASSWORD"},
		{"https://server3.webkicks.de/demo", "", "test", "environment variables not set: WK_USERNAME"},
		{"https://server3.webkicks.de/", "test", "test", "parse WK_CHATURL"},
	}

	for _, tt := range tests {
		t.Run(tt.url+", "+tt.username+", "+tt.password, func(t *testing.T) {
			t.Setenv("WK_CHATURL", tt.url)
			t.Setenv("WK_USERNAME", tt.username)
			t.Setenv("WK_PASSWORD", tt.password)
			gotChatURL, gotCredentials, err := fromEnv()
			if err == nil {
				t.Fatalf("fromEnv() = (%+v, %+v), want an error", gotChatURL, gotCredentials)
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("fromEnv() error = %+v, wantErr %q", err, tt.wantErr)
			}
		})
	}
}
