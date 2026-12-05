# Independent review of `encoding/gob.float32FromBits`

**Verdict: FAITHFUL**

The pinned helper decodes the binary64 representation and checks its magnitude against the strict lower bound `MaxFloat32` and inclusive upper bound `MaxFloat64`. At and below the lower bound it returns the original binary64 value. Infinities and NaNs also pass through, while an above-threshold finite magnitude panics with the original error inside `gobError`. The theorem independently characterizes the overflow interval by binary64 exponent and fraction, including the partial interval at exponent 1150, with exact unchanged bits and error token in the appropriate branches. [Go 1.27.0 conversion](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/decode.go#L321-L332) · [Error wrapper](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/error.go#L26-L30) · [Lean model](../../../../lean/GoLean/Encoding/Gob/Float32FromBits.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,096 profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=float32FromBits`. The inputs include 96 explicit sign and error boundary combinations and 17,000 arbitrary or adjacent words per PCG seed pair `(17,0)`, `(103,0)` and `(2027,0)`. The independent native control passed eleven literal input-word cases. It checks immediately below, at and above the threshold, both signs, exact panic wrapper contents for sentinel, nil and typed-nil errors, and unchanged NaN, infinity, subnormal and ordinary binary64 bits. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/float32-from-bits/review`. [Reviewer control](../../../../difftest/encoding/gob/float32-from-bits/review/main.go)

Including the exact cutoff in the overflow interval, removing the finite upper bound, and retaining the sign bit in the magnitude comparison each failed the kernel proof. The native literal cases distinguish these mutations at the cutoff, infinity, and the negative word just above the magnitude cutoff respectively. Float32 storage conversion and wire decoding are outside the claim.

Evidence SHA-256: `921b91f637357b9f0d507be1d7563ca41c9f4f4c05eb941064040198dbacc37f`
