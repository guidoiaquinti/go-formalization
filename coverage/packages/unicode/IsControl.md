# Independent review of `unicode.IsControl`

**Verdict: FAITHFUL**

The pinned Latin-1 property mask and the out-of-range branch correspond to the C0 and C1 control intervals. The Lean theorem characterizes both intervals over signed inputs. Omitting U+009F breaks the theorem. The reviewer control checks both runs of controls and confirms that other Unicode categories return false. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/graphic.go#L81-L87) · [Lean model](../../../lean/GoLean/Unicode/Classification.lean)

The shared comparison checked 65,693 signed runes, including 5,693 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The reviewer control checked every code point through U+10FFFF and five signed out-of-range values on Go 1.27.0 on darwin/arm64. The claim covers default Unicode 17.0.0 membership. The model abstracts the search strategy. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review-membership/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsControl
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review-membership
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `e4d8eee2769efaff1c968427da9a65cfc36d6e0ce9867bbfa97c0a9660463348`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
