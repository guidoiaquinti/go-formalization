# Independent review of `math/cmplx.NaN`

**Verdict: FAITHFUL**

The pinned zero-argument constructor copies the scalar NaN into both components. The theorems establish the exact words and classification as NaN without infinity. Changing only the low payload bit in the imaginary component preserves classification but fails `nan_words`.

The direct Go 1.27.0 darwin/arm64 comparison and independent control passed for the single constructor profile. The control checks both words against a separate call to `math.NaN`. The shared comparison also passed 60,400 component pairs and the infinity constructor profile. No seed applies to this constructor.

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=NaN
```

[Model](../../../../lean/GoLean/Math/Cmplx/SignAndNaN.lean) · [Comparison](../../../../difftest/math/cmplx/sign-and-nan/check.go) · [Independent control](../../../../difftest/math/cmplx/sign-and-nan/review-constructors/main.go)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The zero-argument witness and independent control reproduced the scalar NaN word twice. Changing only the imaginary payload failed nan_words.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `9bb4473c7d5963c2608f83221980d0216e37cb118ded73a6092fc381fb1eedbc`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
