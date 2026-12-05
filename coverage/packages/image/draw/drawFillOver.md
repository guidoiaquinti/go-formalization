# Independent review of `image/draw.drawFillOver`

**Verdict: FAITHFUL**

## Current revalidation

The region theorem follows source-over flooring and byte conversion through every strided pixel. The native control checks multiple rows and their untouched padding. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `e7fb2dc71ea5fe295ac7a5fab2cb89feedabffde618c09d245daf9e385b51238`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `772b381c7ffbfc881c55fcd166dfecfa476e406f1f28c25abac9fc1769edcd20`.


The registered region theorem now specifies each RGBA channel via a common-denominator Over formula, uses the declared destination stride and leaves bytes outside the four-byte writes intact. The proof connects this formula to the staged flooring and byte conversion of the pinned implementation. The independent Go fixture checks two rows and the intervening padding.

The initial review was HOLLOW because dropping the destination term preserved every theorem. On runner row `0 1 2 1 1 0 0 0 4 3 3 42 32768 0 0 32768`, the mutation changed `[255,64,119,201;134,103,92,229]` to `[128,0,0,128;128,0,0,128]`. The repaired channel bridge rejects that mutation. The region theorem also rejects exchanging red and blue or writing only to the first row.

The exact comparison passed 51,288 profiles on Go 1.27.0 darwin/arm64, including 288 fixed boundaries and 17,000 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent Go and Lean controls passed on the repaired evidence.

[Go helper](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L389-L409) · [Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go) · [Independent control](../../../../difftest/image/draw/fill-copy/review-over/main.go)

The December 3, 2026 replay passed the shared 206,016-profile comparison and the existing paired controls. The relevant model, driver and controls are unchanged. The original omitted-destination and forward-traversal mutations still fail.

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/FillCopy.lean) · [Comparison](../../../../difftest/image/draw/fill-copy/check.go)

Previous evidence digest `6c0fede6a511430752ec1d1caed5ffeaddb5add6920c2430e65bc37d41c75454`.
