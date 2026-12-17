// Package iban validates International Bank Account Numbers (ISO 13616) with the mod-97 check of ISO 7064.
package iban

import (
	"errors"
	"fmt"
	"strings"
)

// Account is a validated IBAN, split into its parts.
type Account struct {
	IBAN        string `json:"iban"`        // electronic format: upper case, no spaces
	Formatted   string `json:"formatted"`   // print format: groups of four characters
	CountryCode string `json:"countryCode"` // ISO 3166-1 alpha-2
	CheckDigits string `json:"checkDigits"`
	BBAN        string `json:"bban"` // the domestic account number
}

// lengths holds the IBAN length of common countries; other countries get the generic 15 to 34 range.
var lengths = map[string]int{
	"AT": 20, "BE": 16, "CH": 21, "DE": 22, "DK": 18, "ES": 24, "FI": 18, "FR": 27, "GB": 22,
	"IE": 22, "IT": 27, "LU": 20, "NL": 18, "NO": 15, "PL": 28, "PT": 25, "SE": 24,
}

// Validate checks an IBAN, written with or without spaces, and returns its parts.
// It returns an error that says why when the IBAN is not valid.
func Validate(iban string) (Account, error) {
	s := strings.ToUpper(strings.Join(strings.Fields(iban), ""))
	if s == "" {
		return Account{}, errors.New("IBAN is empty")
	}
	if len(s) < 15 || len(s) > 34 {
		return Account{}, fmt.Errorf("IBAN must have 15 to 34 characters, got %d", len(s))
	}
	for i, r := range s {
		letter := r >= 'A' && r <= 'Z'
		digit := r >= '0' && r <= '9'
		if (i < 2 && !letter) || (i >= 2 && i < 4 && !digit) || (!letter && !digit) {
			return Account{}, fmt.Errorf("IBAN has an unexpected character %q at position %d", r, i+1)
		}
	}
	country := s[:2]
	if want, ok := lengths[country]; ok && len(s) != want {
		return Account{}, fmt.Errorf("an IBAN of %s has %d characters, got %d", country, want, len(s))
	}
	if mod97(s[4:]+s[:4]) != 1 {
		return Account{}, errors.New("IBAN check digits are wrong")
	}
	return Account{IBAN: s, Formatted: format(s), CountryCode: country, CheckDigits: s[2:4], BBAN: s[4:]}, nil
}

// mod97 computes the remainder by 97 of the number written by s, with letters A to Z as 10 to 35.
func mod97(s string) int {
	r := 0
	for _, c := range s {
		if c >= 'A' {
			r = (r*100 + int(c-'A'+10)) % 97
		} else {
			r = (r*10 + int(c-'0')) % 97
		}
	}
	return r
}

func format(s string) string {
	var b strings.Builder
	for i, c := range s {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(c)
	}
	return b.String()
}
