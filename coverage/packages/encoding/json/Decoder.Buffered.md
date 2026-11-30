# Independent review of `encoding/json.Decoder.Buffered`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e434a87f2bc672278e8a639577513dd55e321681bdc32543856ce3ecaf4a1f9`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:107–109`. Creates independent readers from the same unread buffer and does not consume input. A direct probe after a five-digit number returns the original whitespace and comma from both readers.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
