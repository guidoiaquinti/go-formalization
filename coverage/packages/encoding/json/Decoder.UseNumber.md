# Independent review of `encoding/json.Decoder.UseNumber`

**Verdict: FAITHFUL**

Evidence SHA-256: `b242b42f9da75ff7fd478a1a6db1df4c780a54e40780996a08fdd90253af03e8`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:54–58`. Enables the effective legacy number flag and preserves option identity when already set. An independent direct decode preserves the decimal spelling of an integer beyond float64 exact precision after two calls.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
