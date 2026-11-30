# Independent review of `encoding/json/jsontext.Pointer.IsValid`

**Verdict: FAITHFUL**

Evidence SHA-256: `45bf749c1ba58bd8ad86a9fb2bb5afa00334724d68503dd3a50ddb496cb94307`

Reviewed pinned Go 1.27.0 `src/encoding/json/jsontext/state.go:99–109`. Validates the leading slash on nonempty input, recognizes only the two adjacent tilde escapes, and distinguishes the valid encoding of U+FFFD from malformed input.

On darwin/arm64, the focused Lean build and all 61,920 native and Lean rows passed using seeds 17, 2718 and 65537. Fourteen independent literal cases rejected fourteen alternatives. Three native-only sequence probes independently check retained cursor behavior across re-entry. [Independent control](../../../../../difftest/encoding/json/jsontext/pointer/review/main.go)
