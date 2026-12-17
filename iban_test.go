package iban

import "testing"

func TestValidate(t *testing.T) {
	valid := map[string]string{
		"DE89 3704 0044 0532 0130 00": "DE89 3704 0044 0532 0130 00",
		"gb82west12345698765432":      "GB82 WEST 1234 5698 7654 32",
		"FR1420041010050500013M02606": "FR14 2004 1010 0505 0001 3M02 606",
	}
	for in, formatted := range valid {
		a, err := Validate(in)
		if err != nil || a.Formatted != formatted {
			t.Errorf("Validate(%q) = %+v, %v", in, a, err)
		}
	}
	a, _ := Validate("DE89370400440532013000")
	if a.CountryCode != "DE" || a.CheckDigits != "89" || a.BBAN != "370400440532013000" {
		t.Errorf("parts: %+v", a)
	}
	for _, in := range []string{"", "DE88370400440532013000", "DE8937040044053201300", "1E89370400440532013000", "DE89-3704-0044-0532-0130-00"} {
		if _, err := Validate(in); err == nil {
			t.Errorf("Validate(%q): want an error", in)
		}
	}
}
