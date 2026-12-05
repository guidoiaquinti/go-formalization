# Independent review of `runtime.printcomplex64`

**Verdict: FAITHFUL**

The pinned runtime widens its input to complex128 and calls the internal complex formatter in shortest general mode with a 64-bit total width. That formatter halves the width and formats the real and imaginary values at binary32 precision. The model uses the original binary32 carriers and reuses the established float formatter. Its two sign theorems characterize the emitted bytes according to the first character of the imaginary text, and its concrete theorems check negative zero and a finite rounding boundary. This scope covers emitted bytes with sufficient destination capacity. Routing to stderr and panic-time logging are outside scope.

The scoped comparison captures calls to the exact runtime declaration through a test-only buffer bridge. It covers 60,225 binary32 carrier pairs, with 225 boundary pairs and 20,000 each from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`. The lead ran the exact differential on the integrated tree.

The independent reviewer control uses eight literal expected strings, including signed zeros, adjacent finite values, minimum subnormal, maximum finite, both infinity signs, and NaN text. Formatting the widened carrier at binary64 precision failed two cases. Always inserting a plus before the imaginary text failed four, including cases with negative zero and signed infinity text.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=printcomplex64` and `go run difftest/runtime/print-complex64/review/main.go`.

Evidence SHA-256: `fab48572136d25f6ccbd89e1345bbcc2ae13153bad199c1185f557fe49cc0e97`
