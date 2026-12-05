# Independent review of `image/draw.DrawMask`

**Verdict: FAITHFUL**

## Current revalidation

The proof retains mask alignment and opacity after clipping, and applies the correct overlap order. The control checks typed and generic routes, both operations, and a multirow witness. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `e40e7294cfe8882f27a788670b5891e0a82ca951b95cfa1a919fdde4a8629333`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `d6927d7282f060e91d98f8817a8533fc2c88661105d85c224acb9e12a653e45e`.


The initial theorem constrained only empty clipped rectangles. The added theorem fixes the clipped region, translated source and mask origins, row order, and resulting pixel fold. The independent specification computes the source, destination, and mask indices separately. The kernel rejected treating all supplied mask opacities as opaque, processing only the first masked row, and forcing forward order for masked copies. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L116) · [Lean model](../../../../lean/GoLean/Image/Draw/Composite.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,360 profiles, including 360 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Nine exact Go reviewer profiles cover both named operations, typed and generic inputs, nil and sampled mask opacity, translated mask bounds, clipped outside pixels, and downward overlap. The shared control also checks one independent fixed multirow Lean witness for this entry point. [Comparison](../../../../difftest/image/draw/composite/check.go) · [Reviewer control](../../../../difftest/image/draw/composite/review-mask/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=DrawMask
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Composite.lean) · [Comparison](../../../../difftest/image/draw/composite/check.go)

Previous evidence digest `a257050579d38c7141d6e53ad31ed070cf23824941c68a1e12e7ae658ec6245e`.
