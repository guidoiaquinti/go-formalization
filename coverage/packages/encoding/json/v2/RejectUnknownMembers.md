# Independent review of `encoding/json/v2.RejectUnknownMembers`

**Verdict: FAITHFUL**

Evidence SHA-256: `0c4cb0d13e958c3a2c0ed49a9f6e4a2e769a02806f5676387a6ac7652947535a`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/options.go:237–243`. The option word uses bit 24 and a separate low value bit. V2 defaults leave this flag unset.

On darwin/arm64, the focused Lean build and exhaustive two-input direct Go and Lean replay passed. The independent control checked 18 Lean fields against 18 alternate fields, all seven exact native setter words for both booleans, both option join orders, and absence of spill into neighboring flags. [Independent control](../../../../../difftest/encoding/json/v2/option-flags/review/main.go)
