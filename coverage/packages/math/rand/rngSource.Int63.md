# Independent review of `math/rand.rngSource.Int63`

**Verdict: FAITHFUL**

Evidence SHA-256: `7b9a97044b27d52a37039a2f9199f616c8f73ffc24aaba07e47433a924377417`

The pinned source makes the complete Uint64 transition before masking the returned word to 63 bits. The Lean theorem equates the output to the unsigned word modulo 2⁶³ and preserves the exact state returned by the Uint64 model. Its range theorem proves nonnegative signed conversion, and the nil theorem preserves delegated panic classification.

The same-package comparison replays 60,012 Go and Lean profiles on pinned Go 1.27.0 darwin/arm64. Twelve fixed cases and 20,000 scenarios per PCG seed 17, 2718, and 65537 on stream 0 check cursors, output and vector state. The independent control checks two successive calls from a cursor boundary. The first call returns 1 and stores the full high-bit word. The second returns 6 and incorporates the previous stored word. Masking the stored feed word and omitting the return mask both fail the control. The control also verifies nil receiver panic.

[Model](../../../../lean/GoLean/Math/Rand/SourceInt63.lean) · [Comparison](../../../../difftest/math/rand/rng-int63/check.go) · [Reviewer control](../../../../difftest/math/rand/rng-int63/review/main.go)
