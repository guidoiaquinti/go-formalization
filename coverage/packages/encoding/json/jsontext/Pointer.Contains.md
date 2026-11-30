# Independent review of `encoding/json/jsontext.Pointer.Contains`

**Verdict: FAITHFUL**

Evidence SHA-256: `b737f193f065e128ecc1ecbfc9ddcb94ac4d2ac64abdeff3c49e5ba4d7baddf6`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:113–118`. Uses raw prefix matching, requiring a slash after a shorter prefix and allowing equality. Literal rows show that malformed or unrooted text can satisfy the raw boundary check.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
