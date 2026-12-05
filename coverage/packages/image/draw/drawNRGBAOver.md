# Independent review of `image/draw.drawNRGBAOver`

**Verdict: FAITHFUL**

## Current revalidation

The proof uses widened NRGBA alpha and exact premultiplication before source-over arithmetic. The control checks unequal strides and nonzero origins over multiple rows. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `da9bbe151d185f6730cb487eb8045c34209f51abb1d62e52f2793035cbf61e21`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `d0edc3bad06d62d920e1dd7c8b33f5ba5e7781de649b8b36e6a661d08bd9732c`.


The initial theorem checked one fully transparent pixel. Restricting the NRGBA routines to `min h 1` rows preserved all theorems while leaving the second row unmodified. Swapping the premultiplied red and green outputs also preserved all theorems. On compiled input `0 2 2 1 1 1 1 3 5 42 1 200 100 50 128` this changed the first destination pixel from `[227,114,144,201]` to `[177,164,144,201]`. The repaired theorem characterizes every aligned coordinate with independent strided offsets, the proved NRGBA premultiplication formula, destination attenuation, and high-byte conversion. Both mutations now fail kernel checking. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L507) · [Lean model](../../../../lean/GoLean/Image/Draw/Convert.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,192 profiles, including 192 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks partially transparent and opaque source pixels across two rows at nonzero origins with unequal strides. It checks untouched destination bytes and source immutability. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/convert/check.go) · [Reviewer control](../../../../difftest/image/draw/convert/review-nrgba/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawNRGBAOver
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Convert.lean) · [Comparison](../../../../difftest/image/draw/convert/check.go)

Previous evidence digest `57c8b5c0d27b466470f7006c0898880a2e9aa94bf8f286b52599005a371bce1b`.
