# Independent review of `encoding/gob.toInt`

**Verdict: FAITHFUL**

The pinned helper logically shifts the unsigned word by one and conditionally complements the resulting signed word when the original low bit is set. The Lean theorem equates that source-shaped operation with independent parity arithmetic for every 64-bit input. If `q` is the integer quotient of the unsigned word by two, the result is `q` for even inputs and `-q-1` for odd inputs. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/decoder.go#L113-L119) · [Lean model](../../../../lean/GoLean/Encoding/Gob/ToInt.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 116,544 words in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=toInt`. The inputs include all 65,536 low words, eight higher-width boundary words, and 17,000 arbitrary uint64 words per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed eleven literal expectations covering both parities around zero, beyond the uint32 boundary, the high input bit, and both signed endpoints. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/to-int/review`. [Reviewer control](../../../../difftest/encoding/gob/to-int/review/main.go)

Three kernel mutations were rejected. A signed right shift, negation instead of bitwise complement, and using the second-lowest bit as the sign flag all broke `gobToInt_spec`. The native literal cases at `0x8000000000000000`, `1`, and `2` distinguish those changes respectively. The review concerns only pure word conversion.

Evidence SHA-256: `0ea7f1927a040cddc2324e4dcf4ff58aa4251a72fa5c7b0c296fc5eef2992e9e`
