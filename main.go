package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Error: No command provided.")
		os.Exit(1)
	}

	validCommands := map[string]bool{
		"validate":    true,
		"generate":    true,
		"information": true,
		"issue":       true,
	}

	cmd := os.Args[1]

	if !validCommands[cmd] {
		fmt.Fprintln(os.Stderr, "Error: Unknown command:", cmd)
		os.Exit(1)
	}

	for i := 2; i < len(os.Args); i++ {
		if validCommands[os.Args[i]] {
			fmt.Fprintln(os.Stderr, "Error: Multiple commands detected or invalid command order.")
			os.Exit(1)
		}
	}

	args := os.Args[2:]

	switch cmd {
	case "validate":
		handleValidate(args)
	case "generate":
		handleGenerate(args)
	case "information":
		handleInformation(args)
	case "issue":
		handleIssue(args)
	}
}
