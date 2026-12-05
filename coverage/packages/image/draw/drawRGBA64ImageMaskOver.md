# Independent review of `image/draw.drawRGBA64ImageMaskOver`

**Verdict: FAITHFUL**

## Current revalidation

The model takes all four source channels from the represented RGBA64At operation and includes the destination term under partial coverage. The native control checks separate origins and partial alpha. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `2a160ca428ac33a8f1409b0b3176d4ba4771384dd8888ff764214df3220e11e0`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `6647ecca41ad25c88e10667a7ea681a7aa26709ad5a89ef2ccd27a14895cef4d`.


The registered nonempty theorem now specifies a complete strided raster traversal with all four RGBA64At channels and alpha supplied by an arbitrary represented callback, the exact source coordinates, and both per-channel blend terms. It covers distinct and same-image traversal. The separate empty theorem preserves the destination. The independent native control composites red over blue through a mask of 128 at distinct image origins and confirms `[128,0,127,255]`.

The initial review was HOLLOW because removing the destination term preserved every theorem. On runner row `3 1 1 0 0 0 0 0 0 0 0 0 0 0 128 0 0 0 0`, the mutant produced `[73,34,71,56]` instead of `[73,106,245,161]`. The repaired four-channel bridge rejects the same mutation. The strided theorem also rejects forcing forward traversal or swapping the callback coordinates.

The exact comparison passed 51,240 profiles on Go 1.27.0 darwin/arm64, including 240 fixed boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The shared native and Lean controls passed on the repaired evidence.

[Go method](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L749-L794) · [Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go) · [Independent control](../../../../difftest/image/draw/mask-over/review/main.go)

The December 3, 2026 replay passed the shared 204,720-profile comparison and the existing paired controls. Changes to the shared raster proof add Gray and Glyph coverage and preserve the RGBA and RGBA64 equations. The original forward-traversal and omitted-destination mutations still fail.

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go)

Previous evidence digest `7d57484d6e2d5d78e8c4f541cb9f03e43b0a7656a88917a471c968b7d0d8731d`.
