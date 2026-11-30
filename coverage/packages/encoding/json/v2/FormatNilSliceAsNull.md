# Independent review of `encoding/json/v2.FormatNilSliceAsNull`

**Verdict: FAITHFUL**

Evidence SHA-256: `6b8edf2bee49c102824105bda2f11c4cf4061b814687241c846387614ea7eaa2`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:168–174`. The option word uses bit 21 and a separate low value bit. The control distinguishes the slice and map flags and checks explicit false under V2 defaults.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
