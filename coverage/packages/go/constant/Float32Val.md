# Independent review of `go/constant.Float32Val`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatObservers.lean) · [Comparison](../../../../difftest/go/constant/float-observers/check.go)

Evidence SHA-256: `40f988df852c951c3598c2935df80e63169ef528b6b2750a849d61297e4ab77c`

The pinned small-int branch returns the binary32 conversion and compares the converted value cast back to int64 with the input. The direct native MaxInt64 witness on darwin/arm64 returns 2^63 with exact=true. The Lean non-saturating profile reports false at that witness and native amd64 was unexecuted locally. The model delegates the initialized rational and big.Float cases to their binary32 conversion models, preserves signed underflow and maps Unknown to a false exactness flag. The nine native control fixtures reject architecture-independent exactness, always-exact rational results and sign loss on underflow. The native and Lean differential matched 561 boundaries and 120,000 samples.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Differential samples used seeds 17, 2718 and 65537. Run it with `go run difftest/go/constant/float-observers/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
