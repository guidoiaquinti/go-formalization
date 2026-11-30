# Independent review of `go/types.derefStructPtr`

**Verdict: FAITHFUL**

Evidence SHA-256: `b20e5fd6b0cc09d359882ae4564c69a2d82b5d0a7f6fa275114658d23093b033`

Reviewed pinned Go 1.27.0 `src/go/types/lookup.go:645–652`. Uses Underlying before the pointer check and again on the pointed-to base. A named pointer to a struct returns the struct base. A pointer to a named struct returns the actual named base. A nil Pointer value is skipped, whereas a nonnil Pointer with nil base panics.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/receiver-helpers` matched all 112 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/receiver-helpers/review/main.go)
