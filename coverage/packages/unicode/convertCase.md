# Independent review of `unicode.convertCase`

**Verdict: FAITHFUL**

The pinned operation selects the supplied delta and uses offset parity for alternating ranges, including titlecase taking the upper parity. The Lean theorems characterize all three selectors and the invalid-selector and nil cases. Choosing lower parity for alternating titlecase breaks the selected-case theorem. The native control checks ordinary signed deltas, alternating parity at odd range starts and below a range start, and invalid or nil panic outcomes. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L231-L247) · [Lean model](../../../lean/GoLean/Unicode/CustomCase.lean)

The comparison ran 60,280 profiles, including 280 boundaries. The samples use PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` with 20,000 each. The independent native control checked 9 outcomes for this declaration on Go 1.27.0 on darwin/arm64. The claim covers sorted, disjoint case ranges with Unicode endpoints and representable rune arithmetic. [Comparison](../../../difftest/unicode/custom-case/check.go) · [Reviewer control](../../../difftest/unicode/custom-case/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=convertCase
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/custom-case/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `97b656abf38ecc673481358daf534c4ab7ffcfb165419e45932dacbbf97be969`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
