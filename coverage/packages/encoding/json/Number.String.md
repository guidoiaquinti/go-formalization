# Independent review of `encoding/json.Number.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `4f8695be2517d6b4428ff8dce4f177292ed30367f61683cd1a53758e1e415cd0`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_decode.go:197` under its default JSON configuration. The conversion preserves the underlying bytes for every defined Number representation. The kernel theorem returns its input unchanged, and direct calls check the identity on malformed literals and non-UTF-8 bytes. The independent controls distinguish the spelling `01e+000` from `1` and distinguish raw 0xff from a replacement rune.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/encoding/json/legacy-string` compared 1,008 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Each row invokes all four declarations. `go run ./difftest/encoding/json/legacy-string/review` independently checks five literal rows and rejects thirteen altered outputs across the group. [Independent control](../../../../difftest/encoding/json/legacy-string/review/main.go)
