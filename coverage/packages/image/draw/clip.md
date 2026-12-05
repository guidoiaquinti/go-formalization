# Independent review of `image/draw.clip`

**Verdict: FAITHFUL**

## Current revalidation

The proof translates source and mask bounds from the original destination minimum before intersecting, then shifts the supplied origins. The control checks the exact masked and unmasked rectangles. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `f84d6ad20dfc495f441e089b3aedaf1568745eb11e1d91c755980a33bf9703c7`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `5cd19dfa87d9304740e689635b3ea55358bcf18dcefd7d0f3452b4d5897fd133`.


The initial theorem fixed only the absence of a mask origin. Intersecting the source bounds without translation preserved the theorem and changed the unmasked control rectangle and origin from `(3,4)-(6,8)`, `(10,20)` to the zero rectangle and `(7,16)`. Leaving both origins unchanged also preserved the theorem and changed the masked control origins from `(10,21)`, `(30,40)` to `(9,19)`, `(29,38)`. The repaired equations now characterize the translated intersections and the wrapped origin updates, and both mutations fail the kernel check. The signed-origin hypotheses hold for native Go points. The mask case assumes a supplied mask-origin pointer, and the model assumes the input pointers are nonaliased. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L83-L101) · [Model](../../../../lean/GoLean/Image/Draw/Helpers.lean)

The exact Go 1.27.0 darwin/arm64 comparison passed 51,960 profiles, including 960 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Both independent witnesses pass through the exact in-package Go call and the original Lean driver. [Comparison](../../../../difftest/image/draw/helpers/check.go) · [Reviewer control](../../../../difftest/image/draw/helpers/review-clip/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=clip
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Helpers.lean) · [Comparison](../../../../difftest/image/draw/helpers/check.go)

Previous evidence digest `0328c215ed699db896da06f7f30063f0618f4252a662faecbdfacc981a873f43`.
