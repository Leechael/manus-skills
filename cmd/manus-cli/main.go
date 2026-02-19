package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/leechael/manus-cli/internal/cmd"
)

func main() {
	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs(preprocessArgs(os.Args[1:]))
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
	os.Exit(cmd.ExitCode(err))
}

// preprocessArgs rewrites unix-style "-N" to a positional arg for head/tail.
// "head -5 <id>" → "head 5 <id>"
func preprocessArgs(args []string) []string {
	out := make([]string, len(args))
	copy(out, args)
	for i := 0; i < len(out); i++ {
		if out[i] == "head" || out[i] == "tail" {
			for j := i + 1; j < len(out); j++ {
				a := out[j]
				if len(a) > 1 && a[0] == '-' && a[1] != '-' {
					if _, err := strconv.Atoi(a[1:]); err == nil {
						out[j] = a[1:] // -5 → 5
						return out
					}
				}
			}
			return out
		}
	}
	return out
}
