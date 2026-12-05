# Independent review of `image/draw.drawGlyphOver`

**Verdict: FAITHFUL**

## Current revalidation

The strided theorem preserves the zero-mask no-write route and specifies partial coverage arithmetic. The control checks both mask cases across multiple rows. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `bb33ade99b756507c525b8f0a0ad58e419d62c2d524a5e63d4d9975617fa4fe4`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `7ded86a28328c5392b83d1763ac01c63c0f0d310ad28e911e45c3eb23de54051`.


The initial theorem checked one pixel with zero mask. Restricting this routine to `min h 1` rows preserved every theorem. On compiled input `0 2 2 1 1 0 0 1 1 3 2 4 42 0 128 32768 0 0 32768`, the changed model left the second row at `[13,206,184,202,3,98,12,163]` instead of `[74,154,138,216,66,73,9,186]`. The repaired theorem characterizes the mask-weighted channel equation across the full strided region, including the zero-mask skip. The same mutation fails the kernel check. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L617) · [Lean model](../../../../lean/GoLean/Image/Draw/MaskOver.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,120 profiles, including 120 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control covers zero and partial mask across two rows with nonzero mask and destination origins and checks adjacent and guard bytes. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/mask-over/check.go) · [Reviewer control](../../../../difftest/image/draw/mask-over/review-glyph-gray/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawGlyphOver
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go)

Previous evidence digest `67893fee35a896b548d0ccf39a91a89b12adb785ec443f795fca3549eab27501`.
