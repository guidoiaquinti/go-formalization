# Independent review of `encoding/json/v2.Deterministic`

**Verdict: FAITHFUL**

Evidence SHA-256: `007339ff4183fa83918bba1339141a19591fc9e86f21dc51880427224ff68d04`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:155–161`. The option word uses bit 19 and a separate low value bit. V2 defaults explicitly set this option false.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
