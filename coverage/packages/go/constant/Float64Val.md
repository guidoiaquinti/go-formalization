# Independent review of `go/constant.Float64Val`

**Verdict: FAITHFUL**

Evidence SHA-256: `b0f76bb2c6d8f9a0cbfa4bf7e6194565a4fbc1dc1a90779db56adb98ace8029a`

The pinned small-int branch returns the binary64 conversion and compares the converted value cast back to int64 with the input. The direct native MaxInt64 witness on darwin/arm64 returns 2^63 with exact=true. The Lean non-saturating profile reports false at that witness and native amd64 was unexecuted locally. A wide integer 2^600+2^547+1 distinguishes Go's intermediate rounding to 512 significant bits from direct integer-to-binary64 conversion. The controls also reject collapsing the fractional exactness or underflow sign. The native and Lean differential matched 561 boundaries and 120,000 samples.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Differential samples used seeds 17, 2718 and 65537. Run it with `go run difftest/go/constant/float-observers/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
