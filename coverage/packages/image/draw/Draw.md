# Independent review of `image/draw.Draw`

**Verdict: FAITHFUL**

## Current revalidation

The wrapper proof preserves the requested Op with an implicit opaque mask and computes the compositing coordinates independently. The control checks both named operations and an untouched neighbor. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `74c0f4c3e643b73c6c73f4eea731f426ccabe3db1122e0a615bbe83bbd15f5e8`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `997c9916ad63e009530a39785e3452eea2d7341f27f50523d306dc3843455f78`.


The original wrapper theorem fixed delegation to the opaque-mask model with the selected operation. The initial proof allowed replacing the destination contribution in `combine` with zero for `Over`. That mutation changed the sampled RGBA64 tuple from `(18063,18058,18048,61759)` to `(17846,17842,17834,52283)` on input `0 64 0 0 3 2 0 0 0 0 1 0 0 0 42 0`. The first repair connected the wrappers to an opaque compositing equation and rejected that mutation. A subsequent stride-plus-one mutation still compiled because the two region folds shared the same index calculation. It changed the full-image digest from `2705734570891342890` to `8515732061012495424` on the same row. The strengthened specification now computes the coordinates independently and rejects that mutation as well. The clip and backward-order dependencies have separate equations for the modeled cases. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L110) · [Model](../../../../lean/GoLean/Image/Draw/Composite.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,360 profiles, including 360 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control checks exact `Src` and `Over` for both wrappers, confirms an out-of-source neighbor stays untouched, and checks the original Lean outputs at the multirow witness for each wrapper, including the digest that distinguishes the stride mutation. [Comparison](../../../../difftest/image/draw/composite/check.go) · [Reviewer control](../../../../difftest/image/draw/composite/review-wrappers/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=Draw
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Composite.lean) · [Comparison](../../../../difftest/image/draw/composite/check.go)

Previous evidence digest `8a00e3b56a8316d7aa7e342582714649b6e3d0eaddb1adbc1fd832efebd6c1a5`.
