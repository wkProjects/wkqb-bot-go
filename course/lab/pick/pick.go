// Package pick runs one experiment of a module, chosen on the command line.
package pick

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// Run calls the experiment named by the first command line argument.
func Run(experiments map[string]func()) {
	if len(os.Args) == 2 {
		if experiment, ok := experiments[os.Args[1]]; ok {
			experiment()
			return
		}
	}
	names := slices.Sorted(maps.Keys(experiments))
	fmt.Fprintln(os.Stderr, "usage: go run ./mNN <experiment>")
	fmt.Fprintln(os.Stderr, "experiments:", strings.Join(names, ", "))
	os.Exit(2)
}
