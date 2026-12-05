# Independent review of `image/draw.drawRGBAMaskOver`

**Verdict: FAITHFUL**

## Current revalidation

The model widens source RGBA bytes and reverses overlapping traversal for the same image. The control checks that the original source contributes after a one-pixel shift. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `5d0d0f4148963e9d06fce3f9ddeb5cc4fb4c48bf1728fe7ce7d2253daf951652`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `f4009d2f79660a4c9c989234ced0569a98ebac4a0420ca4894ed710da7b03eb3`.


The registered nonempty theorem now specifies a complete strided raster traversal, including both directions, the fixed widening of all four source bytes, the corresponding mask byte, and the per-channel source and destination terms. It reads from the current buffer at each step, using the proven overlap-direction predicate for the same-image case. The separate empty theorem preserves the destination. The independent native control shifts the source pixels right by one and observes the original green pixel in the second destination slot.

The initial review was HOLLOW because forcing forward traversal preserved every theorem. On runner row `2 2 1 1 0 0 0 0 0 0 0 0 0 1 255 0 0 0 0`, the mutation changed the second destination pixel from `[87,126,124,173]` to `[41,152,25,217]`. The repaired strided theorem rejects the same mutation.

The exact comparison passed 51,240 profiles on Go 1.27.0 darwin/arm64, including 240 fixed boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The shared native and Lean controls passed on the repaired evidence.

[Go method](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L695-L747) · [Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go) · [Independent control](../../../../difftest/image/draw/mask-over/review/main.go)

The December 3, 2026 replay passed the shared 204,720-profile comparison and the existing paired controls. Changes to the shared raster proof add Gray and Glyph coverage and preserve the RGBA and RGBA64 equations. The original forward-traversal and omitted-destination mutations still fail.

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go)

Previous evidence digest `b8d02848ca3a0e798bd8f23961ce4689ab4c3508afdd238df7ee81f2a36471ad`.
