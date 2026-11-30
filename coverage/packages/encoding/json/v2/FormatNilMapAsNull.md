# Independent review of `encoding/json/v2.FormatNilMapAsNull`

**Verdict: FAITHFUL**

Evidence SHA-256: `cf631dc48b88ffa3f4b7b7bc6ba4ebac50e0dc1ef30f3c641708ca15eac4a0a2`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:180–186`. The option word uses bit 20 and a separate low value bit. The control distinguishes it from the slice flag and checks that V2 defaults explicitly set it false.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
