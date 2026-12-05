# Independent review of `image/draw.Op.Draw`

**Verdict: FAITHFUL**

## Current revalidation

The wrapper supplies the receiver Op and the implicit opaque mask. The control checks exact wrapper results for Src and Over. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `4474ef1544205026acb1cc27d6739584e06f8c84bc02d6a4a29f8006b21b7b3c`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `9271416ea9141b18921533af388fdd16e87b92994e3766c63f809e6be17eb4d8`.


The original wrapper theorem fixed delegation to the opaque-mask model with the selected operation. The initial proof allowed replacing the destination contribution in `combine` with zero for `Over`. That mutation changed the sampled RGBA64 tuple from `(18063,18058,18048,61759)` to `(17846,17842,17834,52283)` on input `2 64 0 0 3 2 0 0 0 0 1 0 0 0 42 0`. The first repair connected the wrappers to an opaque compositing equation and rejected that mutation. A subsequent stride-plus-one mutation still compiled because the two region folds shared the same index calculation. It changed the full-image digest from `2705734570891342890` to `8515732061012495424` on the same row. The strengthened specification now computes the coordinates independently and rejects that mutation as well. The clip and backward-order dependencies have separate equations for the modeled cases. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L55) · [Model](../../../../lean/GoLean/Image/Draw/Composite.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,360 profiles, including 360 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control checks exact `Src` and `Over` for both wrappers, confirms an out-of-source neighbor stays untouched, and checks the original Lean outputs at the multirow witness for each wrapper, including the digest that distinguishes the stride mutation. [Comparison](../../../../difftest/image/draw/composite/check.go) · [Reviewer control](../../../../difftest/image/draw/composite/review-wrappers/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=Op.Draw
```

## Review refresh

The pinned method passes receiver selection and an implicit opaque mask directly to DrawMask. The current opaque specification still computes pixel channels and addressing independently. Destination clipping and source alignment use the separately reviewed clip equations, and the same-image case uses the independently characterized backward order. The exact replay passed all 51,360 method profiles and the registered native and Lean control witnesses on Go 1.27.0 and Lean 4.35.0. The destination-term and stride mutations from the earlier review still failed the independent pixel and coordinate proofs. Hardwiring the method to Src also made both operation-preserving theorems fail kernel checking. [Comparison](../../../../difftest/image/draw/composite/check.go) · [Reviewer control](../../../../difftest/image/draw/composite/review-wrappers/main.go) · [Model](../../../../lean/GoLean/Image/Draw/Composite.lean)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Composite.lean) · [Comparison](../../../../difftest/image/draw/composite/check.go)

Previous evidence digest `391468e4b0f1e3854f7ae169e01a72d5a44197b8c1a448f9f63c003ea2fc99b2`.
