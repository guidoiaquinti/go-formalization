# Independent review of `encoding/gob.floatBits`

**Verdict: FAITHFUL**

The pinned method reads the input representation with `math.Float64bits` and reverses its bytes. The Lean theorem quantifies over each output bit position for every 64-bit input and independently fixes its input position, including sign, exponent, and all NaN payload bits. The proof uses the kernel-checked theorem for `reverseBytes64`. The scope is the binary64 representation read by the method, with wire encoding, decoding and floating-point arithmetic outside the claim. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/encode.go#L210-L213) · [Lean model](../../../../lean/GoLean/Encoding/Gob/FloatBits.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,144 words in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=floatBits`. The in-package fixture independently interprets the same eight bytes in the opposite byte order. It covers 16 boundaries and patterns, all single-bit words and complements, and 17,000 inputs per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control passed 10 native calls using five literal pairs in both directions. Those pairs include negative zero, a subnormal, an asymmetric per-byte bit pattern, and NaNs with distinct payloads and signs. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/float-bits/review`. [Reviewer control](../../../../difftest/encoding/gob/float-bits/review/main.go)

Replacing byte reversal with identity or forcing the input bit at the binary64 NaN quiet-bit position each failed `floatBits_bytePositions`. The asymmetric byte pattern distinguishes identity, and the control's signaling NaN payload distinguishes forced quieting.

Evidence SHA-256: `3b8974959d480475749012ff96728dcd7ebad51c822b8d7e1cb348b2aa7cca49`
