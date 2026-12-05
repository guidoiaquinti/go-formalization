# Independent review of `go/types.align`

**Verdict: FAITHFUL**

The pinned source first asserts that the input is nonnegative and that the alignment is one of 1, 2, 4 or 8. It rounds to the least multiple at or above the input, then returns that result as a signed Go int64 word. An already aligned input stays unchanged. For example, aligning MaxInt64 to 2 yields MinInt64. The rejection theorem covers every invalid signed pair and the rounding theorem covers all four accepted alignments by proving the mask equivalent to arithmetic rounding before signed interpretation.

The exact author comparison covers 60,345 profiles using an arbitrary-precision rounding oracle. It includes 345 boundary pairs and 20,000 each from PCG seed pairs `(17,0)`, `(103,0)` and `(2027,0)`. Its assertion check verifies the pinned source location suffix while the model abstracts installation-path text. The lead ran the scoped differential.

The independent control checks 19 literal pairs. It asserts the exactly aligned boundary and first overflow for the supported alignments, ordinary rounding and the exact assertion class for negative values, zero, nonpowers and a power above eight. A rounding-down substitute failed five controls. Saturating instead of wrapping failed four. Omitting the nonnegative-input guard accepted two rejected pairs, and accepting unbounded positive powers of two accepted one.

Run `make diff TARGET=go/types PACKAGE=go/types SYMBOL=align` and `go run difftest/go/types/align/review/main.go`.

Evidence SHA-256: `914e9f9a263f5610314f66496bac2971b757ca1498d3ce4e1d158af4feb5d7a9`
