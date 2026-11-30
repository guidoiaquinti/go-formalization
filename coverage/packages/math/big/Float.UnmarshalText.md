# Independent review of `math/big.Float.UnmarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `e8ce650` against pinned Go 1.27.0. A fresh receiver retains the successfully rounded prefix after a trailing-byte error. Early errors retain the initial precision and the sign consumed by the scanner. The error wraps both the quoted input and the parser diagnostic.

Pinned Go and Lean passed 61,536 cases with seeds 17, 2718, and 65537. Five independent fixtures covered EOF, early signed zero, both levels of NUL-byte quoting, rounded prefix retention, and signed infinity. A temporary model that discarded the prefix on an error failed the NUL fixture. The restored control and three-theorem kernel audit passed. After building `godiff-math-big-float-unmarshal`, run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-unmarshal/review`.

The claim covers fresh receivers and bounded ASCII arithmetic input.

Evidence SHA-256: `7cf92885b621df98d4186e20ae765e3b434d77bcd45edf16c41c3a11fc265d13`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd05b5cb209d371b9e98fa5ac52caa153e180d5c3e52340e2f0c0e0e04a161bd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `22f745a15675c1cc0caa1f31bb422a0c9bb99552521f29653e46ebaeb3aa825d`.

I independently replayed 1,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `ff77a9fd8c94d00fedc789bae5e82d990205595befb4ba19b851f46938700df7`.
