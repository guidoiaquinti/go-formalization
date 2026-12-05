# Independent review of `image/draw.drawFillSrc`

**Verdict: FAITHFUL**

## Current revalidation

The model writes the high channel bytes into the initial row and copies that row through the relevant stride. The control checks a padded two-row fill. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `1f9994cc1d2deb03a877e0b1b04bf100f4efeebad6b58d348a0d0a191772c95d`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `87bd46487f13deba2bca652e2215e23346a39bde92f2bac4842e129096ff5ba0`.


The initial theorem fixed one pixel on a single row. Reducing the copied byte count to zero on every later row preserved every local theorem. For input `1 2 2 1 1 0 0 0 4 3 3 42 255 256 32768 65535`, the mutation left the second row at `[13,206,184,202,3,98,12,163]`. The expected row is `[0,1,128,255,0,1,128,255]`. The repaired theorem characterizes the full strided output as high-byte writes to the first row followed by full row snapshots into the remaining rows. Its replacement windows preserve neighboring bytes. The same mutation now fails the kernel proof. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L411-L433) · [Lean model](../../../../lean/GoLean/Image/Draw/FillCopy.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,288 profiles, including 288 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks a two-row fill at a nonzero offset in a padded buffer. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/fill-copy/check.go) · [Reviewer control](../../../../difftest/image/draw/fill-copy/review-src/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawFillSrc
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go)

Previous evidence digest `2e012d9de02c82c8177462424a7a19b1788d292a7439ddec00e49617eb7ee9aa`.
