package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func handleValidate(args []string) {
	var numbers []string
	var fromStdin bool

	for _, arg := range args {
		if arg == "--stdin" {
			fromStdin = true
			break
		}
	}

	if fromStdin {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := scanner.Text()
			numbers = append(numbers, strings.Fields(line)...)
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading from stdin:", err)
			os.Exit(1)
		}
		if len(numbers) == 0 {
			fmt.Fprintln(os.Stderr, "Error: No input provided for validation.")
			os.Exit(1)
		}
	} else {
		numbers = args
	}

	exitCode := 0
	for _, number := range numbers {
		cleaned := strings.ReplaceAll(number, " ", "")
		if IsValid(cleaned) {
			fmt.Println("OK")
		} else {
			fmt.Fprintln(os.Stderr, "INCORRECT")
			exitCode = 1
		}
	}

	os.Exit(exitCode)
}
