# Independent review of `encoding/json/jsontext.Pointer.AppendToken`

**Verdict: FAITHFUL**

Evidence SHA-256: `ebfc1063e36ee47f8881678017db211a76acb9ee74e75fafb0c963edb7927900`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:133–136`. Appends one slash to the unchanged pointer and escapes the supplied token. The literal rows distinguish an empty token, escaped slash and tilde, and invalid input replaced per decoded byte.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
