# Independent review of `image/draw.drawGrayMaskOver`

**Verdict: FAITHFUL**

## Current revalidation

The theorem fixes the opaque gray contribution, alpha mask, and coordinate-based traversal. The native control checks a two-row partial-mask witness. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `a1f1227d6813de3bd56ca8a9d4bd9d3c83f48a6b941465bb098235aa613e4a33`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `b828cf52495df6df0dfb816c50149e10e5a92c77ca020e545b2dccd0b9ba6896`.


The initial theorem checked one black source pixel under an opaque mask. Replacing the three gray channels by `gray % 1` preserved every theorem. On compiled input `1 2 2 1 1 0 0 1 1 3 2 4 42 0 128 32768 0 0 32768`, the change replaced the first destination pixel `[242,179,234,201]` with `[126,63,119,201]`. The repaired theorem characterizes all strided coordinates, three replicated gray channels, opaque source alpha, and the pinned order. The original black-source mutation and a forward-only mutation fail the kernel check. With disjoint buffers, native pixel checks observe the result across overlapping coordinates while the theorem fixes the order. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L645) · [Lean model](../../../../lean/GoLean/Image/Draw/MaskOver.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,120 profiles, including 120 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control covers zero and partial mask across two rows with nonzero mask and destination origins and checks adjacent and guard bytes. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/mask-over/check.go) · [Reviewer control](../../../../difftest/image/draw/mask-over/review-glyph-gray/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawGrayMaskOver
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/MaskOver.lean) · [Comparison](../../../../difftest/image/draw/mask-over/check.go)

Previous evidence digest `e9709fc6449fb8b4c7ada7a25836913fdb9ac8bed6c40a39ced8311456bd4c93`.
