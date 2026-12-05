# Independent review of `go/types.unifyMode.String`

**Verdict: FAITHFUL**

The pinned method switches on the complete native unsigned word. Modes zero, assign, exact and both flags have four distinct names. Any other input uses unsigned decimal formatting after the literal prefix `mode `. The two proofs state exact outputs for all four named values and for every natural value at least four. The latter covers every other representable native mode. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/go/types/unify.go#L113-L139) · [Lean model](../../../../lean/GoLean/Go/Types/UnifyModeString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 116,729 profiles in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=unifyMode.String`. This includes the complete uint16 range, host unsigned power-of-two boundaries and maximum, and 17,000 inputs each from PCG seed pairs `(17,0)`, `(103,0)` and `(2027,0)`. The independent in-package control passed ten literal comparisons spanning all labels, unnamed flag mixtures, decimal formatting, the host unsigned high bit and maximum. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/unify-mode-string/review`. [Reviewer control](../../../../difftest/go/types/unify-mode-string/review/main.go)

Three separate Lean mutations failed kernel checking. Dropping the comma from the combined label failed `namedModes`. Treating any mode congruent to one modulo four as assign and truncating unnamed values to 32 bits both failed `numericFallback`. The control distinguishes the latter two mutations at mode 5 and the 64-bit high bit respectively.

Evidence SHA-256: `f374fe89fb7cd127dc7b230e3d9a98f30aa03b64b9917b5d24bb1a50cfe6cc33`
