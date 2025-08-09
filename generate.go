package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"
)

func handleGenerate(args []string) {
	var numbers []string
	var isPick bool
	var validCards []string

	for _, arg := range args {
		if arg == "--pick" {
			isPick = true
			continue
		}
		cleaned := strings.ReplaceAll(arg, " ", "")
		numbers = append(numbers, cleaned)
	}

	exitCode := 1
	for _, number := range numbers {
		numStars := strings.Count(number, "*")

		if numStars == 0 {
			fmt.Fprintln(os.Stderr, "Error: The input has no asterisks (*).")
			os.Exit(1)
			return
		}

		if numStars > 4 || !strings.HasSuffix(number, strings.Repeat("*", numStars)) {
			fmt.Fprintln(os.Stderr, "Error: The input must have up to 4 asterisks (*) at the end.")
			os.Exit(1)
			return
		}

		valid := generateCombinations(number, numStars)
		validCards = append(validCards, valid...)
	}

	if len(validCards) > 0 {
		exitCode = 0
		sort.Strings(validCards)

		if isPick {
			rand.Seed(time.Now().UnixNano())
			fmt.Println(validCards[rand.Intn(len(validCards))])
		} else {
			for _, card := range validCards {
				fmt.Println(card)
			}
		}
	}

	os.Exit(exitCode)
}

func generateCombinations(number string, numStars int) []string {
	var allValidCards []string
	prefix := number[:len(number)-numStars]

	for i := 0; i < int(math.Pow(10, float64(numStars))); i++ {
		candidate := fmt.Sprintf("%s%0*d", prefix, numStars, i)
		if IsValid(candidate) {
			allValidCards = append(allValidCards, candidate)
		}
	}
	return allValidCards
}
