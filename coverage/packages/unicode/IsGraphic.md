# Independent review of `unicode.IsGraphic`

**Verdict: FAITHFUL**

The pinned classifier uses the Latin-1 graphic mask and the GraphicRanges union for higher runes. The Lean theorem adds the exact space-separator code points to printable membership. Substituting White_Space for Zs fails the theorem. The reviewer control explicitly lists the 16 non-ASCII space separators, so it checks that U+00A0 is graphic while U+0085, U+2028, and U+2029 are excluded. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/graphic.go#L24-L39) · [Lean model](../../../lean/GoLean/Unicode/Classification.lean)

The comparison ran 68,671 signed runes, including 8,671 boundaries and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The independent native control checked every Unicode code point and five signed out-of-range values on Go 1.27.0 on darwin/arm64. The claim covers default Unicode 17.0.0 membership. The model abstracts the Latin-1 mask and range search. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review-print/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsGraphic
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review-print
```

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all six comparisons and nine controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `0d50cd645f7e31787add3bd1fb560ebb870bf7c4694d1e07a4db2e89d87bf6b4`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
