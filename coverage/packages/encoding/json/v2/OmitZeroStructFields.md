# Independent review of `encoding/json/v2.OmitZeroStructFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d1b4ab56848c86f8b7b3cd8fc3500e679c8c513c10c8aa7fabcd2d873992078`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:196–202`. The option word uses bit 22 and a separate low value bit. V2 defaults leave this flag unset.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
