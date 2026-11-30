# Independent review of `encoding/json.InvalidUTF8Error.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `1a073dfe4c26df1c8089718ab6fb14f8bf237bfd8f7c0d2e9ea696af71a41fb0`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_encode.go:239–241` under its default JSON configuration. The exact prefix precedes strconv.Quote of the supplied raw string. The model reuses the pinned printable-rune ranges and invalid-byte escape logic. The nil theorem matches a direct nil-receiver dereference. Independent controls distinguish valid U+FFFD from a truncated UTF-8 byte sequence and check quoting of tabs, quote marks, U+00A0, and byte 0xff.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/encoding/json/legacy-string` compared 1,008 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Each row invokes all four declarations. `go run ./difftest/encoding/json/legacy-string/review` independently checks five literal rows and rejects thirteen altered outputs across the group. [Independent control](../../../../difftest/encoding/json/legacy-string/review/main.go)
