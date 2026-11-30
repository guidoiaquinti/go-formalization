# Independent review of `go/types.isValidName`

**Verdict: FAITHFUL**

Literal controls distinguish first and subsequent digits in ASCII, Arabic-Indic and a supplementary decimal range. They retain the empty string and a keyword, accept letters outside the BMP, reject combining marks and non-decimal numeric categories, and check NUL, overlong, surrogate, truncated, and invalid-byte UTF-8 sequences. Native enumeration checks the pinned Letter and Digit classification independently from the Lean tables.

Pinned Go 1.27.0 and compiled Lean agreed on all 1,112,064 Unicode scalar values in each of two positions, 4,096 raw fragment strings, and 30,000 generated strings (seeds 17, 2718, 65537) on darwin/arm64. Twenty literal controls passed and rejected twenty altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/valid-name/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/valid-name/review`.

Evidence SHA-256: `47fe43f718bd2bcf032198e2533717dbbc6529e706f507d8c215ecf0218391af`
