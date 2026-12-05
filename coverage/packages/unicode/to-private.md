# Independent review of `unicode.to`

**Verdict: FAITHFUL**

The pinned helper returns the replacement rune and false for invalid selectors. For valid selectors the returned flag denotes a matching range, including a zero delta. The Lean result theorem characterizes both returned fields. Changing the flag to false on a hit breaks the theorem. The native control distinguishes hits, identity mappings, misses, and signed extreme invalid selectors. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L251-L259) · [Lean model](../../../lean/GoLean/Unicode/CustomCase.lean)

The comparison ran 60,280 profiles, including 280 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The independent native control checked nine outcomes on Go 1.27.0 on darwin/arm64. The claim covers sorted, disjoint case ranges with Unicode endpoints and representable rune arithmetic. [Comparison](../../../difftest/unicode/custom-case/check.go) · [Reviewer control](../../../difftest/unicode/custom-case/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=to
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/custom-case/review
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `1e4205954f20cf0dae4bfc28267727d2a9392908fbf099bcd456b528b1978775`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
