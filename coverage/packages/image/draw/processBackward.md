# Independent review of `image/draw.processBackward`

**Verdict: FAITHFUL**

## Current revalidation

The model checks image equality before overlap and origin ordering. The geometry control covers equal and distinct images, boundary contact, both origin axes, and the existing tracked panic. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `857007089c63240b21ce4e31814a11eb9017c199dbba8d5b12ad3c06283ec53d`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `105c97114b1d60c760bb8889ac9d0755679dcfdaf3b0992a818f71dabe2193e3`.


The initial distinct-only theorem allowed the equal branch to decline every backward copy and the incomparable branch to return false. Both mutations built and changed the results for destination rectangle `(4,4)-(8,8)` and source origin `(3,4)`. The repaired theorems characterize the equal branch by translated overlap and lexicographic origin order, and fix the outcome for incomparable inputs. Both original mutations now fail to prove the corresponding theorem. The equality classification abstracts actual Go interface comparison. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L103-L107) · [Lean model](../../../../lean/GoLean/Image/Draw/Helpers.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 51,120 exact profiles, including 120 boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Six independent witnesses exercise horizontal and vertical order, a later origin, touching edges, distinct image pointers, and a matching noncomparable dynamic type. The author comparison also replays the public drawing discrepancy with incomparable images. [Comparison](../../../../difftest/image/draw/helpers/check.go) · [Reviewer control](../../../../difftest/image/draw/helpers/review-geometry/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=processBackward
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Helpers.lean) · [Comparison](../../../../difftest/image/draw/helpers/check.go)

Previous evidence digest `bfc967022e41f734dcd2006ca6abf30bdfe7e6e197e08c064af1606bba0c8995`.
