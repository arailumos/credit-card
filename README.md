
# Credit Card 

A Go-based tool for validating, generating, retrieving information, and issuing random credit card numbers.

## Features

- **Validate**: The validate feature checks if a credit card number is valid using Luhn's Algorithm.
- **Generate**: The generate feature creates possible credit card numbers by replacing asterisks (*) with digits.
- **Information**: The information feature provides details about the card based on data in brands.txt and issuers.txt.
- **Issue**: The issue feature generates a random valid credit card number for a specified brand and issuer.

## Usage

### Validate
Validates credit card numbers using the Luhn algorithm. Outputs whether the number is valid or not.

**Requirements**:
- Accepts multiple card numbers.
- Accepts a flag to read card numbers from stdin.

**Usage Examples**:
```bash
$ ./creditcard validate "4400430180300003"
OK
```

For multiple card numbers:

```bash
$ ./creditcard validate "4400430180300003" "5105105105105100"
OK
OK
```

To read from stdin:

```bash
$ echo "4400430180300003" | ./creditcard validate --stdin
OK
```

### Generate
Generates possible credit card numbers by replacing up to 4 asterisks (*) in the provided number.

**Requirements**:
- Asterisks (*) must be at the end of the given number (maximum 4).
- Generated numbers are printed in ascending order.
- Supports `--pick` flag to randomly pick a valid number.

**Usage Examples**:
```bash
$ ./creditcard generate "440043018030****"
4400430180300003
4400430180300011
4400430180300055
...

$ ./creditcard generate --pick "440043018030****"
4400430180304385
```

### Information
Outputs card number, validity, brand, and issuer based on the data in `brands.txt` and `issuers.txt`.

**Requirements**:
- Can read from stdin with the `--stdin` flag.
- Accepts multiple card numbers.
- Provides information about the card's brand and issuer.

**Usage Examples**:
```bash
$ ./creditcard information --brands=brands.txt --issuers=issuers.txt "4400430180300003"
4400430180300003
Correct: yes
Card Brand: VISA
Card Issuer: Kaspi Gold
```

You can also provide multiple card numbers in a single execution:

```bash
$ ./creditcard information --brands=brands.txt --issuers=issuers.txt "4400430180300003" "5105105105105100"
4400430180300003
Correct: yes
Card Brand: VISA
Card Issuer: Kaspi Gold

5105105105105100
Correct: yes
Card Brand: MasterCard
Card Issuer: Mastercard Inc.
```

### Issue
Generates a random valid credit card number for a specified brand and issuer.

**Requirements**:
- Requires the `--brands` and `--issuers` file paths, along with the `--brand` and `--issuer` flags to specify the card details.

**Usage Examples**:
```bash
$ ./creditcard issue --brands=brands.txt --issuers=issuers.txt --brand=VISA --issuer="Kaspi Gold"
4400430180300003
```

This command generates a random credit card number for the specified brand (`VISA`) and issuer (`Kaspi Gold`) based on predefined brand and issuer data in `brands.txt` and `issuers.txt`.

## Installation

To install the project, clone this repository and build the Go executable.

```bash
git clone git@git.platform.alem.school:armakhat/creditcard.git
cd creditcard
go build -o creditcard .
```

## Usage

After building the program, you can use the following commands based on the features:

### Validate Usage
```bash
$ ./creditcard validate [card_number...] [--stdin]
```

### Generate Usage
```bash
$ ./creditcard generate [card_number] [--pick]
```

### Information Usage
```bash
$ ./creditcard information --brands=[brands_file] --issuers=[issuers_file] [card_number...]
```

### Issue Usage
```bash
$ ./creditcard issue --brands=[brands_file] --issuers=[issuers_file] --brand=[brand_name] --issuer=[issuer_name]
```

## File Structure

```text
.
├── creditcard.go         # Main file containing the logic for command execution
├── luhn.go               # Luhn's Algorithm implementation for credit card validation
├── validate.go           # Handling of credit card validation
├── generate.go           # Handling of credit card number generation
├── info.go               # Handling of card information retrieval
├── issue.go              # Handling of credit card number issuance
├── brands.txt            # File containing card brand prefixes
├── issuers.txt           # File containing issuer prefixes
├── go.mod                # Go module definition
└── README.md             # Project documentation
```

## Contributors

- [armakhat](https://platform.alem.school/git/armakhat)

---











