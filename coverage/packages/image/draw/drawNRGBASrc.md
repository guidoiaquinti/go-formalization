# Independent review of `image/draw.drawNRGBASrc`

**Verdict: FAITHFUL**

## Current revalidation

The proof applies the pinned premultiplication and writes its high bytes directly. The control checks partially transparent and opaque pixels and untouched destination bytes. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `a2909daf3c24bbc3d109b33c540acd5b3fca04ee136b0d501e14540f6eeb16ca`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `ac013fb4e9d5d81a8d8f2556ceeeada48882c6330bee6a5628d771cfb2fc1527`.


The initial theorem checked one fully transparent pixel. Restricting the NRGBA routines to `min h 1` rows preserved all theorems while leaving the second row unmodified. Swapping the premultiplied red and green outputs also preserved all theorems. On compiled input `1 2 2 1 1 1 1 3 5 42 1 200 100 50 128` this changed the first destination pixel from `[100,50,25,128]` to `[50,100,25,128]`. The repaired theorem characterizes every aligned coordinate with independent strided offsets, the proved NRGBA premultiplication formula, and exact high-byte replacement. Both mutations now fail kernel checking. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L544) · [Lean model](../../../../lean/GoLean/Image/Draw/Convert.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,192 profiles, including 192 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks partially transparent and opaque source pixels across two rows at nonzero origins with unequal strides. It checks untouched destination bytes and source immutability. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/convert/check.go) · [Reviewer control](../../../../difftest/image/draw/convert/review-nrgba/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawNRGBASrc
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Convert.lean) · [Comparison](../../../../difftest/image/draw/convert/check.go)

Previous evidence digest `ae1f1c6ba7dbd8404391afb5afb983772f28df4c04c11cf75972c4ab35099bce`.
