# Independent review of `image/draw.drawCopySrc`

**Verdict: FAITHFUL**

## Current revalidation

The model takes each row snapshot before writing, processing rows bottom-up when the destination begins below the source. The control checks downward overlap and padding. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `e6d324067c8a75032869703bab48639eb3bafdbc6762f6ed4955110afd80cb07`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `7c0e20c0f1e61c954abe6dd49778b26b2b9c07f5dc7d7ea778ff2ceaa63747f8`.


The initial theorem fixed the zero-height result. Replacing the order expression with `ordered h false` preserved every local theorem and corrupted a downward overlapping copy. The compiled witness `2 2 2 0 1 0 0 0 1 2 2 42 0 0 0 0` changed its destination rows from `[84,155;246,71]` to `[84,155;84,155]`. The repaired theorem characterizes the complete output by explicit strided row offsets, traversal order, and a snapshot of each row before its writes. The replacement window preserves bytes outside that row. The same mutation now fails the kernel proof. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L483-L505) · [Lean model](../../../../lean/GoLean/Image/Draw/FillCopy.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 52,152 profiles, including 1,152 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks a downward overlapping two-row copy including padding. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/fill-copy/check.go) · [Reviewer control](../../../../difftest/image/draw/fill-copy/review-src/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawCopySrc
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go)

Previous evidence digest `8ed5ed5b3a2b68fc75f3a48cdc632b6d559f1e75e8c14db90ed1e132c4fd5d32`.
