# Independent review of `encoding/json.NewDecoder`

**Verdict: FAITHFUL**

Evidence SHA-256: `8c4c4930eb6db03941c8c14ea424bf225ec017d786cfe786bcb310aed3fa455e`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:38–50`. Wraps bytes.Buffer in an interface-only reader view and keeps the original object identity. The independent cases contrast the bytes buffer with strings.Reader. Initial error and lookahead flags are clear, and the legacy defaults are installed.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
