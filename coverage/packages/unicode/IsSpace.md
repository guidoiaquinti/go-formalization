# Independent review of `unicode.IsSpace`

**Verdict: FAITHFUL**

The pinned Latin-1 switch has exactly eight members, and the remaining members come from White_Space. The two Lean theorems characterize both branches. Removing U+0085 NEXT LINE breaks the Latin-1 theorem. The reviewer control lists all 25 whitespace runes explicitly and checks that every other code point returns false. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/graphic.go#L128-L138) · [Lean model](../../../lean/GoLean/Unicode/Classification.lean)

The shared comparison checked 65,693 signed runes, including 5,693 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The reviewer control checked every code point through U+10FFFF and five signed out-of-range values on Go 1.27.0 on darwin/arm64. The claim covers default Unicode 17.0.0 membership. The model abstracts the search strategy. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review-membership/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsSpace
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review-membership
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `91ea1028ac59f7806837129dad77f5935b4a59fc872588589e56929b3e74c0fd`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
