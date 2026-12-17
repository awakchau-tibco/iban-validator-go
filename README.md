# iban-validator-go

A small Go module that validates International Bank Account Numbers (IBAN, ISO 13616) with the mod-97 check
(ISO 7064). It is the public module of the TIBCO Flogo® 3 **Custom Go Code** sample, which calls `Validate` from a
Flogo flow through the Go Code activity (Module Source External, Module Access Public).

```go
import "github.com/awakchau-tibco/iban-validator-go"

acct, err := iban.Validate("DE89 3704 0044 0532 0130 00")
// acct.Formatted == "DE89 3704 0044 0532 0130 00", acct.CountryCode == "DE", acct.BBAN == "370400440532013000"
```

`Validate` accepts an IBAN with or without spaces, in any case. It returns an error that says why when the IBAN is not
valid: wrong length (for the country, or outside 15 to 34 characters), an unexpected character, or wrong check digits.

Licensed under the Apache License 2.0.
