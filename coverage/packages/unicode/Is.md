# Independent review of `unicode.Is`

**Verdict: FAITHFUL**

The pinned entry point dereferences a table before checking the rune, and its two paths require both range bounds and stride congruence. The Lean theorems characterize nil and negative cases and give explicit bounds and divisibility in both table partitions. Removing the stride test breaks both membership theorems. The native control tests 18 and 19 ranges per partition, including holes, inclusive members, partition endpoints, and signed extremes. Nil tables panic for negative, BMP, and supplementary runes. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L89-L168) · [Lean model](../../../lean/GoLean/Unicode/RangeIs.lean)

The comparison ran 60,114 cases, including 114 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The independent native control ran 45 cases on Go 1.27.0 on darwin/arm64. The claim covers sorted disjoint ranges with positive strides, partitioned into BMP and supplementary Unicode ranges. The model abstracts the native search strategy and panic payload. [Comparison](../../../difftest/unicode/range-is/check.go) · [Reviewer control](../../../difftest/unicode/range-is/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=Is
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/range-is/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `869c087341e9e343437138b67a2d74384715714afe04be75f8379737cda13845`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
