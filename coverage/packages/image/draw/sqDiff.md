# Independent review of `image/draw.sqDiff`

**Verdict: FAITHFUL**

## Current revalidation

The model retains the pinned 32-bit wrapped square and unsigned shift. The channel theorem proves division by four for the documented 16-bit range, and wider agreement is tested. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `adc4fbec0c16998f8f6b15f6dd1dd223c9e2616234bcc3e18d6547a20fceb607`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `34fec3ff5d9855326cd51c455f295748406efa9b6f8416e1777ffe269aecf4b8`.


The pinned int32 subtraction and uint32 square both wrap at 32 bits. The final shift is unsigned. The model uses that exact bit-vector arithmetic. The theorem proves the squared absolute channel distance divided by four for all documented 16-bit channel pairs. Wider int32 profiles exercise the pinned wrap behavior through the comparison. A one-bit shift mutant fails the imported channel theorem. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L948-L955) · [Lean model](../../../../lean/GoLean/Image/Draw/Helpers.lean) · [Arithmetic proof](../../../../lean/GoLean/Image/Color/SqDiff.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 51,121 exact profiles, including 121 boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Eight independent witnesses include both operand orders, rounding, 16-bit extremes, the square wrap boundary, and opposite int32 extremes. The reviewer control rejects the no-wrap and one-bit-shift alternatives on three and five inputs, respectively. [Comparison](../../../../difftest/image/draw/helpers/check.go) · [Reviewer control](../../../../difftest/image/draw/helpers/review-sqdiff/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=sqDiff
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Helpers.lean) · [Comparison](../../../../difftest/image/draw/helpers/check.go)

Previous evidence digest `d9272a7dbcb5760ed6d81d5d9d07b93e07fb4fd792bd9a16bfb7bba50a91ed65`.
