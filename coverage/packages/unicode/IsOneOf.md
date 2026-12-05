# Independent review of `unicode.IsOneOf`

**Verdict: FAITHFUL**

The pinned loop visits its slice in order and has the same outcomes as In. The Lean step theorem makes the ordered result explicit. Reversing the list fails the theorem. The native control distinguishes a nil table before a match from a nil table after a match, and checks misses, stride holes, negative runes, and empty input. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/graphic.go#L58-L67) · [Lean model](../../../lean/GoLean/Unicode/RangeIs.lean)

The comparison ran 60,200 cases, including 200 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The independent native control ran 7 cases on Go 1.27.0 on darwin/arm64. The claim covers sorted disjoint ranges with positive strides, partitioned into BMP and supplementary Unicode ranges. The model abstracts the native search strategy and panic payload. [Comparison](../../../difftest/unicode/range-is/check.go) · [Reviewer control](../../../difftest/unicode/range-is/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsOneOf
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/range-is/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `a7c96d37ec91f30385e246136f0253e9dadc56a4db836a1b3a05a1b5369ea6f9`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
