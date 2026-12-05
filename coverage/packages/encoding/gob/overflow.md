# Independent review of `encoding/gob.overflow`

**Verdict: FAITHFUL**

The pinned helper constructs a non-nil error from a fixed prefix, the original Go string bytes, and a fixed suffix. The Lean byte theorem gives the whole result for every byte list. The length and extraction theorems characterize the additional 25 bytes and the unchanged name. Allocation and error identity are outside the model. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/decode.go#L108-L110) · [Lean model](../../../../lean/GoLean/Encoding/Gob/OverflowMessage.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,263 names in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=overflow`. The inputs include seven boundary names, every one-byte name, and 17,000 names of length zero through 32 from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed five literal error expectations covering an empty name, leading and trailing spaces, embedded diagnostic suffix text, an embedded quote and backslash, and mixed invalid UTF-8, NUL, Unicode and newline. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/overflow/review`. [Reviewer control](../../../../difftest/encoding/gob/overflow/review/main.go)

Capitalizing the first prefix byte without changing its length and rewriting quotes in the name both failed `overflowMessage_bytes`. The control's literal outputs distinguish both changes. The review covers error-message construction only.

Evidence SHA-256: `1bf1037576d9600fd022320686597e41e07a3adc4c2c8b7f4e195f742142201b`
