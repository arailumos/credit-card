package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func handleInformation(args []string) {
	var brandsPath string
	var issuersPath string

	var fromStdin bool
	var numbers []string

	for _, arg := range args {
		if strings.HasPrefix(arg, "--brands=") {
			brandsPath = strings.TrimPrefix(arg, "--brands=")
		} else if strings.HasPrefix(arg, "--issuers=") {
			issuersPath = strings.TrimPrefix(arg, "--issuers=")
		} else if arg == "--stdin" {
			fromStdin = true
		} else {
			numbers = append(numbers, arg)
		}
	}

	if fromStdin {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				numbers = append(numbers, line)
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "error reading from stdin:", err)
			os.Exit(1)
		}
	}

	if len(numbers) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No input provided for information lookup.")
		os.Exit(1)
	}

	if brandsPath == "" {
		fmt.Fprintln(os.Stderr, "error: --brands path is required")
		os.Exit(1)
	}

	if issuersPath == "" {
		fmt.Fprintln(os.Stderr, "error: --issuers path is required")
		os.Exit(1)
	}

	brandsContents, err := loadPrefixes(brandsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading brands:", err)
		os.Exit(1)
	}

	issuersContents, err := loadPrefixes(issuersPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading issuers:", err)
		os.Exit(1)
	}

	for _, number := range numbers {
		number = strings.TrimSpace(number)
		fmt.Println(number)
		valid := IsValid(number)

		if valid {
			fmt.Println("Correct: yes")
		} else {
			fmt.Println("Correct: no")
		}

		brand := "-"
		issuer := "-"

		if valid {
			brand = MatchByPrefix(number, brandsContents)
			if brand == "" {
				brand = "-"
			}

			issuer = MatchByPrefix(number, issuersContents)
			if issuer == "" {
				issuer = "-"
			}
		}

		fmt.Println("Card Brand:", brand)
		fmt.Println("Card Issuer:", issuer)
	}
}

func MatchByPrefix(card string, contents []Content) string {
	var result string
	longest := 0

	for _, content := range contents {
		if strings.HasPrefix(card, strings.ToLower(content.Prefix)) && len(content.Prefix) > longest {
			result = content.Name
			longest = len(content.Prefix)
		}
	}

	return result
}
