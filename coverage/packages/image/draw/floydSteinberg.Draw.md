# Independent review of `image/draw.floydSteinberg.Draw`

**Verdict: FAITHFUL**

## Current revalidation

The wrapper clips and aligns first, then uses the palette raster with diffusion enabled. The native control checks dithered results and destination pixels outside the clipped region. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `50169ee8ee0376d42149065f8a19f10e378d0d31a659488559454e6c566a567d`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `2ef030d77d2500e18ca8c3a2aeedfca6837c6cf896113ddb3a6079f835179ff0`.


The pinned [Go method](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L72-L79) clips and aligns the request, then invokes palette drawing with diffusion enabled. The initial theorem fixed a one-pixel white image without clipping. The repaired theorem fixes dispatch to the dithered raster, following the independently reviewed clipping equations, and places writes at the clipped raster coordinates.

Changing the wrapper to pass `false` for diffusion previously preserved every theorem. The same mutation now fails the wrapper theorem during kernel checking. On runner row `1 64 -1 0 5 4 0 0 1 0 0 0`, the altered Lean result was `00000000010000000001` and the expected result was `00000010110000001011`. The independent native control clipped a three-pixel request against a two-pixel gray source and checked the two dithered results plus both untouched destination guards.

The exact comparison passed 51,384 cases for this declaration, including 384 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0), on Go 1.27.0 darwin/arm64. The shared native and Lean reviewer controls passed after the repair. Physical palette indices must fit in the destination byte; the model records logical indices.

[Model](../../../../lean/GoLean/Image/Draw/Palette.lean) · [Comparison](../../../../difftest/image/draw/palette/check.go) · [Independent control](../../../../difftest/image/draw/palette/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Palette.lean) · [Comparison](../../../../difftest/image/draw/palette/check.go)

Previous evidence digest `8242bdb5775fe6cd22ba6104a6d27de7e602bb6e54b55f5f9c61a875d736786f`.
