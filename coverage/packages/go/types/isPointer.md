# Independent review of `go/types.isPointer`

**Verdict: FAITHFUL**

Evidence SHA-256: `f46651713ea7c89ee052d10a07aaaae4509caa73942b9ce0a0fb00b4c67378a8`

Reviewed pinned Go 1.27.0 `src/go/types/conversions.go:307–310`. Uses the dynamic type of Underlying and accepts a typed-nil Pointer. The literal cases distinguish that result from deref and include a named type whose underlying type is a pointer.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/receiver-helpers` matched all 112 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/receiver-helpers/review/main.go)
