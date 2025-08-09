package main

import (
	"strconv"
)

func IsValid(cardNumber string) bool {
	if len(cardNumber) < 13 {
		return false
	}

	var sum int
	alternate := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(cardNumber[i]))
		if err != nil {
			return false
		}

		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}
