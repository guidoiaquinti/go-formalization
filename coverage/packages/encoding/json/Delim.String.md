# Independent review of `encoding/json.Delim.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `bdb6034cbaa54c97d9f1444afc452adc42a62f01fad4733552c40ff2d8bf4eca`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_stream.go:205–207` under its default JSON configuration. The declaration applies the signed-rune string conversion for the full int32 domain. The model shares the scalar validation and UTF-8 encoder with AppendRune. The registered negative-one theorem matches direct Go. Fixed controls also distinguish NUL from an empty result, U+10FFFF from U+FFFD, and a surrogate from its invalid UTF-8 byte encoding.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/encoding/json/legacy-string` compared 1,008 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Each row invokes all four declarations. `go run ./difftest/encoding/json/legacy-string/review` independently checks five literal rows and rejects thirteen altered outputs across the group. [Independent control](../../../../difftest/encoding/json/legacy-string/review/main.go)
