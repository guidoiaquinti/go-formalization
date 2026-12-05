# Independent review of `go/constant.Float64Val`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatObservers.lean) · [Comparison](../../../../difftest/go/constant/float-observers/check.go)

Evidence SHA-256: `5eaf5eebff1df55719ea15fec1677895ace58c11165b88dd8d56a5b3ff0bf6a3`

The pinned small-int branch returns the binary64 conversion and compares the converted value cast back to int64 with the input. The direct native MaxInt64 witness on darwin/arm64 returns 2^63 with exact=true. The Lean non-saturating profile reports false at that witness and native amd64 was unexecuted locally. A wide integer 2^600+2^547+1 distinguishes Go's intermediate rounding to 512 significant bits from direct integer-to-binary64 conversion. The controls also reject collapsing the fractional exactness or underflow sign. The native and Lean differential matched 561 boundaries and 120,000 samples.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Differential samples used seeds 17, 2718 and 65537. Run it with `go run difftest/go/constant/float-observers/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
