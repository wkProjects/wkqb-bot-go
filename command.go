package main

import "strings"

// parseCommand splits a chat message like "!greet Frank" into its name and
// arguments. ok is false if the message is not a command.
func parseCommand(text string) (name string, args []string, ok bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", nil, false
	}

	command, found := strings.CutPrefix(fields[0], "!")

	if !found || command == "" {
		return "", nil, false
	}

	return command, fields[1:], true
}
