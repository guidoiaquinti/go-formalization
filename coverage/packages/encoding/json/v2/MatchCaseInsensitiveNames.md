# Independent review of `encoding/json/v2.MatchCaseInsensitiveNames`

**Verdict: FAITHFUL**

Evidence SHA-256: `953bbbe2ea992d214841d1530dc344677e8e181bd7fe0964886abadf47c9bbec`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:225–231`. The option word uses bit 23 and a separate low value bit. V2 defaults explicitly set it false.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
