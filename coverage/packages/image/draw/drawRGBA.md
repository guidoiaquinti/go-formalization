# Independent review of `image/draw.drawRGBA`

**Verdict: FAITHFUL**

## Current revalidation

The region theorem follows the supplied mask and same-image backward traversal in the projected destination. The control checks masked multirow native and Lean outputs. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `b4d66ba9939773ab592d3a4ea169a16a363c3bbfe8aa63edd9b6666f3ebb2f94`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `335a580b48ccb5d367c37c42adb3984e8f577e57e9ffd48a14fb098a3aba68d8`.


The initial theorem constrained only a zero-height region. The added specification covers all processed pixels, including independent strided indices, backward traversal on downward overlap, mask weighting, and conversion to 8-bit storage. The kernel rejected treating a supplied mask as opaque, stopping after the first masked row, and forcing forward order on masked copies. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L795) · [Lean model](../../../../lean/GoLean/Image/Draw/Composite.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,200 masked profiles, including 200 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Nine independent exact Go profiles add the nil-mask cases for both named operations and typed and generic access, plus transparent, partial, opaque, and downward-overlap cases. The control checks three fixed Lean witnesses for this entry point, including both nil-mask operations. [Comparison](../../../../difftest/image/draw/composite/check.go) · [Reviewer control](../../../../difftest/image/draw/composite/review-mask/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawRGBA
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Composite.lean) · [Comparison](../../../../difftest/image/draw/composite/check.go)

Previous evidence digest `95833617d1a7fd7e2acf3576b1ef4ef0d8759bb6bdbc7b08e92c531f1039b4cd`.
