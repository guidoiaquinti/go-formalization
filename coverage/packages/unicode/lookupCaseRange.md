# Independent review of `unicode.lookupCaseRange`

**Verdict: FAITHFUL**

The pinned binary search returns the actual entry in the supplied slice. Sorted, disjoint ranges give a unique match. The Lean theorem characterizes the first in-range entry, and removing the upper bound breaks it. The native control distinguishes returned entry identity from a miss and checks both endpoints and gaps. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L211-L228) · [Lean model](../../../lean/GoLean/Unicode/CustomCase.lean)

The comparison ran 60,280 profiles, including 280 boundaries. The samples use PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` with 20,000 each. The independent native control checked 9 outcomes for this declaration on Go 1.27.0 on darwin/arm64. The claim covers sorted, disjoint case ranges with Unicode endpoints and representable rune arithmetic. [Comparison](../../../difftest/unicode/custom-case/check.go) · [Reviewer control](../../../difftest/unicode/custom-case/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=lookupCaseRange
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/custom-case/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `1fcd419731d303f88efd2e0f05fdcf098f8715d1fd9a173d509a4cd06e9386d7`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
