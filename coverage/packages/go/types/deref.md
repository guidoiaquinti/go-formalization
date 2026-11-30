# Independent review of `go/types.deref`

**Verdict: FAITHFUL**

Evidence SHA-256: `2464d6a96f6f2f8ebfcad49731274be80a8c985d26a69be5d8980e3ad83bbd27`

Reviewed pinned Go 1.27.0 `src/go/types/lookup.go:629–641`. Unalias finds a direct Pointer, but success requires a nonnil Pointer value. The literal cases preserve a nonpointer alias and a nil-pointer alias as the original type, accept a genuine pointer alias, and distinguish a nil base using the built-in Invalid token. The nil-base behavior is on the pinned non-debug build.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/receiver-helpers` matched all 112 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/receiver-helpers/review/main.go)
