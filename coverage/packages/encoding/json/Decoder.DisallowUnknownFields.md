# Independent review of `encoding/json.Decoder.DisallowUnknownFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `fd5d5fb5893885cbce526b3a0f6573bb5f15b3bf33a741982c326e95d63c3568`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:63–67`. Enables rejection and retains option identity when the flag is already true. The native stream case observes the explicit unknown field error after repeated calls.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
