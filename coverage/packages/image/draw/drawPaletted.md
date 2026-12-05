# Independent review of `image/draw.drawPaletted`

**Verdict: FAITHFUL**

## Current revalidation

The raster theorem uses strict-minimum palette selection, preserving the first tied entry, and the four signed diffusion transfers. The native control checks tied colors and diffusion-sensitive gray pixels. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `17c69a49a854bccd4ec27a5590adaec3d773d2b8c200724af791cdd5bb7cbfc6`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `740107f6ca969f9e5f766ebe5aa9cebf8c3ce07c40ac5c49a42aea3528fe71c0`.


The pinned [Go implementation](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L956-L1089) selects a closest entry and optionally diffuses signed error. The initial theorem fixed a single white pixel with diffusion disabled. The repaired proof characterizes the entire raster, using the separately proved strict-minimum palette selection and independent equations for coordinates, signed correction, and all four diffusion weights.

Changing the current-row error weight from 7 to 0 previously preserved every theorem. The same mutation now fails the raster theorem during kernel checking. On runner row `0 64 0 0 5 4 0 0 1 0 0 0`, the altered Lean result was `00000000000010110000` and the expected result was `00000001011000000101`. The independent native control also checked two identical gray pixels that produce indices [0, 0] without diffusion and [0, 1] with diffusion, and checked a duplicate-color palette that selects its first entry.

The exact comparison passed 51,192 cases for this declaration, including 192 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0), on Go 1.27.0 darwin/arm64. The shared native and Lean reviewer controls passed after the repair. Physical palette indices must fit in the destination byte; the model records logical indices.

[Model](../../../../lean/GoLean/Image/Draw/Palette.lean) · [Comparison](../../../../difftest/image/draw/palette/check.go) · [Independent control](../../../../difftest/image/draw/palette/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Palette.lean) · [Comparison](../../../../difftest/image/draw/palette/check.go)

Previous evidence digest `49268439f8c811784b954b37ab1ccfadcd2cc9b7e14665b090b8021797fcb5df`.
