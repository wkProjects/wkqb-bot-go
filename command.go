package main

import "strings"

// parseCommand splits a chat message like "!greet Frank" into its name and arguments,
// where sign is the prefix that marks a command
func parseCommand(sign, text string) (name string, args []string, ok bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", nil, false
	}

	command, found := strings.CutPrefix(fields[0], sign)

	if !found || command == "" {
		return "", nil, false
	}

	return command, fields[1:], true
}
