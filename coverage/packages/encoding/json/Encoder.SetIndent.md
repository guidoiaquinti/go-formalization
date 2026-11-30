# Independent review of `encoding/json.Encoder.SetIndent`

**Verdict: FAITHFUL**

Evidence SHA-256: `126adb00e5c68c0c6a6dbe5ab15930f63b27c77339cb716107aaf02b4960c533`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:166–172`. Stores the supplied prefix and indent exactly and independently, including invalid UTF-8 and NUL. The native stream case also writes an array with the configured prefix and tab indent.

On darwin/arm64, the focused Lean build and all 61,408 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked eleven literal native and Lean rows against eleven alternatives, plus three direct stream cases. [Independent control](../../../../difftest/encoding/json/stream-options/review/main.go)
