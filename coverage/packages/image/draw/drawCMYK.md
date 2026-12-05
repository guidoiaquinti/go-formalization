# Independent review of `image/draw.drawCMYK`

**Verdict: FAITHFUL**

## Current revalidation

The region theorem fixes the conversion and opaque alpha for every selected coordinate. The native control checks separate CMYK values and preservation of unaffected bytes. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `a2535e7138eb21085c4048b92c85ae771ca846e4907c6ae29e697ac402deee45`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `4d84f64d9dd0ec8300f37916b4822dbd2398639125a3b08ed6ff28e5750aea76`.


The initial theorem checked one pixel. Restricting the shared conversion to `List.range (min h 1)` preserved all local theorems. In the compiled witness `3 2 2 1 1 1 1 3 5 42 1 255 0 0 128`, the expected second destination row `[0,127,127,255,0,127,127,255]` became the original untouched bytes `[13,206,184,202,3,98,12,163]`. The repaired theorem covers every modeled coordinate using independent strided offsets and the proved rational CMYK channel formula, with alpha fixed at 255. It rejects the first-row-only mutation. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L596) · [Model](../../../../lean/GoLean/Image/Draw/Convert.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,192 profiles, including 192 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks two dissimilar source pixels at nonzero destination and source offsets, with unequal strides and untouched backing bytes. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/convert/check.go) · [Reviewer control](../../../../difftest/image/draw/convert/review-cmyk-gray/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawCMYK
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Convert.lean) · [Comparison](../../../../difftest/image/draw/convert/check.go)

Previous evidence digest `c619ee832a2ddec8da28d8d682c37c5fed95a6ef46e9ce343b5f93ac90f32998`.
