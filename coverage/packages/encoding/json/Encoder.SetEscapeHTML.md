# Independent review of `encoding/json.Encoder.SetEscapeHTML`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d9288077f70d7b4fd89ccfd883f98ca7e96970e34bd1a480e9c5eee61fb7b4d`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:181–185`. Leaves options unchanged when the requested escape mode matches the prior mode and updates only when they differ. The direct stream case confirms raw HTML characters after disabling the legacy escape mode.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
