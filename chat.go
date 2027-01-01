package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

var chatNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,18}[a-z0-9]$`)

type chatURL struct {
	server string // scheme + host, e.g. "https://server1.webkicks.de"
	cid    string // chat name, lower case, e.g. "kaffee"
}

type credentials struct {
	username string
	password string
}

func parseChatURL(input string) (chatURL, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return chatURL{}, errors.New("empty chat URL")
	}

	u, err := url.Parse(input)
	if err != nil {
		return chatURL{}, fmt.Errorf("invalid URL %q: %w", input, err)
	}

	if u.Scheme != "https" && u.Scheme != "http" {
		return chatURL{}, fmt.Errorf("invalid chat URL %q: must use http or https", input)
	}

	if u.Host == "" {
		return chatURL{}, fmt.Errorf("invalid chat URL %q: empty host", input)
	}

	cleanedPath := strings.ToLower(strings.Trim(u.Path, "/"))
	if !chatNamePattern.MatchString(cleanedPath) {
		return chatURL{}, fmt.Errorf("invalid chat URL %q: must match %s", input, chatNamePattern)
	}
	return chatURL{
		server: u.Scheme + "://" + u.Host,
		cid:    cleanedPath,
	}, nil
}

func (c chatURL) URL() string {
	return c.server + "/" + c.cid
}

func fromEnv() (chatURL, credentials, error) {
	var missing []string
	get := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	rawURL := get("WK_CHATURL")
	rawUsername := get("WK_USERNAME")
	rawPassword := get("WK_PASSWORD")
	if len(missing) > 0 {
		return chatURL{}, credentials{}, fmt.Errorf("environment variables not set: %s", strings.Join(missing, ", "))
	}

	u, err := parseChatURL(rawURL)
	if err != nil {
		return chatURL{}, credentials{}, fmt.Errorf("parse WK_CHATURL: %w", err)
	}

	return u, credentials{
		username: strings.TrimSpace(rawUsername),
		password: rawPassword,
	}, nil
}
