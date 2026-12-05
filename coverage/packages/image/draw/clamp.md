# Independent review of `image/draw.clamp`

**Verdict: FAITHFUL**

## Current revalidation

The saturation equation preserves interior values and clamps both signed int32 extremes. The geometry control covers both thresholds and an interior value. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `74fec03390bc20106c83b614260db7e4024cd5ccd89f7cf9f72770187bffe674`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `40b3ed85a96019d98322696e3f0989f5c86f188148829798547e6a5d0683146a`.


The initial range theorem accepted an implementation that returned zero for every in-range input. That mutant built and returned 0 for 42. The repaired saturation equation now constrains every input to `max 0 (min value 65535)` and the same mutation fails to prove it. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L934-L942) · [Lean model](../../../../lean/GoLean/Image/Draw/Helpers.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 51,011 exact profiles, including 11 boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Seven independent clamp witnesses cover signed int32 extrema, both saturation thresholds, and an interior value. The shared control also checks six processBackward witnesses. [Comparison](../../../../difftest/image/draw/helpers/check.go) · [Reviewer control](../../../../difftest/image/draw/helpers/review-geometry/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=clamp
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Helpers.lean) · [Comparison](../../../../difftest/image/draw/helpers/check.go)

Previous evidence digest `5275566e3309485297ffa36ce50ad75c064bd27bd61fcea281c2ca48e0139fe1`.
