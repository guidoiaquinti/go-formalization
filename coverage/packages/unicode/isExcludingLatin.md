# Independent review of `unicode.isExcludingLatin`

**Verdict: FAITHFUL**

The pinned helper dereferences the table, searches the R16 suffix starting at LatinOffset, and preserves the supplementary search. The Lean theorems characterize the dropped prefix and nil case. Ignoring LatinOffset fails the specification. The native control checks partial and complete prefix removal, retained supplementary hits and stride holes, and nil-table panic even for a negative rune. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L170-L180) · [Lean model](../../../lean/GoLean/Unicode/RangeHelpers.lean)

The comparison ran 60,046 cases, including 46 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The independent native control ran 11 cases through the pinned package overlay on Go 1.27.0 on darwin/arm64. The claim covers sorted, disjoint ranges with positive strides and offsets within the table. The model abstracts the search strategy and panic payload. [Comparison](../../../difftest/unicode/range-helpers/check.go) · [Reviewer control](../../../difftest/unicode/range-helpers/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=isExcludingLatin
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/range-helpers/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `b48688c1ec9ee44afb4940c6ece0a77bbd74d153617f079928c43eb1a6915858`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
