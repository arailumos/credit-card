package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

type Content struct {
	Name   string
	Prefix string
}

func handleIssue(args []string) {
	var brandsPath string
	var issuersPath string
	var brand string
	var issuer string

	for _, arg := range args {
		if strings.HasPrefix(arg, "--brands=") {
			brandsPath = strings.TrimPrefix(arg, "--brands=")
		} else if strings.HasPrefix(arg, "--issuers=") {
			issuersPath = strings.TrimPrefix(arg, "--issuers=")
		} else if strings.HasPrefix(arg, "--brand=") {
			brand = strings.TrimPrefix(arg, "--brand=")
		} else if strings.HasPrefix(arg, "--issuer=") {
			issuer = strings.TrimPrefix(arg, "--issuer=")
		}
	}

	if brand == "" || issuer == "" || brandsPath == "" || issuersPath == "" {
		fmt.Fprintln(os.Stderr, "Error: --brand, --issuer, --brands and --issuers flags are required")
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

	brandPrefix, ok := FindPrefixByName(brandsContents, brand)
	if brand != "" && !ok {
		fmt.Fprintln(os.Stderr, "unknown brand:", brand)
		os.Exit(1)
	}

	issuerPrefix, ok := FindPrefixByName(issuersContents, issuer)
	if issuer != "" && !ok {
		fmt.Fprintln(os.Stderr, "unknown issuer:", issuer)
		os.Exit(1)
	}

	var fullPrefix string
	if strings.HasPrefix(issuerPrefix, brandPrefix) {
		fullPrefix = issuerPrefix
	} else {
		fullPrefix = brandPrefix + issuerPrefix
	}

	suffixLength := 16 - len(fullPrefix)
	if suffixLength <= 0 {
		fmt.Fprintln(os.Stderr, "prefix is too long")
		os.Exit(1)
	}

	rand.Seed(time.Now().UnixNano())
	maxAttempts := 1000000
	for i := 0; i < maxAttempts; i++ {
		suffix := fmt.Sprintf("%0*d", suffixLength, rand.Intn(intPow(10, suffixLength)))
		card := fullPrefix + suffix
		if IsValid(card) {
			fmt.Println(card)
			return
		}
	}

	fmt.Fprintln(os.Stderr, "failed to generate a valid card number")
	os.Exit(1)
}

func intPow(a, b int) int {
	result := 1
	for i := 0; i < b; i++ {
		result *= a
	}
	return result
}

func FindPrefixByName(contents []Content, name string) (string, bool) {
	for _, content := range contents {
		if content.Name == name {
			return content.Prefix, true
		}
	}
	return "", false
}

func loadPrefixes(path string) ([]Content, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var result []Content
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		name := strings.TrimSpace(parts[0])
		prefix := strings.TrimSpace(parts[1])
		result = append(result, Content{Name: name, Prefix: prefix})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
