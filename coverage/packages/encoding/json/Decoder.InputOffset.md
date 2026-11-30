# Independent review of `encoding/json.Decoder.InputOffset`

**Verdict: FAITHFUL**

Evidence SHA-256: `d93b761393ae104620779d58429e31c3ddb52bd1f888551a8ac38c79447a90ce`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:290–311`. Adjusts only the reported offset, and only for a remaining next byte after peek or EOF. The literals distinguish ASCII whitespace, vertical tab, all-whitespace and the EOF delimiter increment. The native probe sees offsets 6, 8 and 9 as the flags change after a multi-byte token.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
