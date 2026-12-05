# Independent review of `image/draw.drawCopyOver`

**Verdict: FAITHFUL**

## Current revalidation

The region theorem follows source-over pixel arithmetic in forward or reverse traversal. The overlapping-copy control checks that the original source pixel still contributes at the next destination. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `714e41b20a0e6b4e8356cc913356f3a85a681f4672a655eba3231af0b764a835`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `d744c1efaab88ac8d41befc96f14c4aeb9e8e42b9791d39c7292b3ca9c361c02`.


The registered region theorem now fixes both the source and destination strides, the four widened source bytes, the per-channel blend, and the traversal on both axes. It models reads from the current buffer before the corresponding writes. The independent Go fixture checks the preserved source on a rightward overlapping copy.

The initial review was HOLLOW because forcing forward traversal preserved every theorem. On runner row `3 2 1 1 0 0 0 0 4 0 0 42 0 0 0 0`, the mutant changed the second destination pixel from `[137,128,150,249]` to `[121,190,62,254]`. The repaired region theorem rejects that mutation and also rejects exchanging the source axes.

The exact comparison passed 51,288 profiles on Go 1.27.0 darwin/arm64, including 288 fixed boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent Go and Lean controls passed on the repaired evidence.

[Go helper](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L435-L478) · [Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go) · [Independent control](../../../../difftest/image/draw/fill-copy/review-over/main.go)

The December 3, 2026 replay passed the shared 206,016-profile comparison and the existing paired controls. The relevant model, driver and controls are unchanged. The original omitted-destination and forward-traversal mutations still fail.

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go)

Previous evidence digest `0bee0c4bd01ad33bbed3f695f7c908691bc6037d35afb4b438e2d7cb4783ccde`.
