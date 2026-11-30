# Independent review of `go/types.Func.hasPtrRecv`

**Verdict: FAITHFUL**

Evidence SHA-256: `faa7a4dc432f0d2180a2d20e65a02c2deb0f86ec0b00d59e7236a88ef544fade`

Reviewed pinned Go 1.27.0 `src/go/types/object.go:472–488`. Uses the declared receiver type whenever both Signature and receiver are present. The independent rows distinguish named pointer types, direct pointers and typed nils against contradictory fallback flags. An absent Signature or receiver uses the stored flag.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/receiver-helpers` matched all 112 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/receiver-helpers/review/main.go)
