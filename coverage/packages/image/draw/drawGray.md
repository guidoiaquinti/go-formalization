# Independent review of `image/draw.drawGray`

**Verdict: FAITHFUL**

## Current revalidation

The region theorem replicates the gray byte into all three color channels and writes opaque alpha. The native control checks independent origins and row strides. All six target comparisons and twelve reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `9c4fbed81712d403fe7bd2be9aba7c13fa9642a4e1c1af77a6b06329e640d654`

## Earlier revalidation

Go 1.27.0 darwin/arm64. All six pinned comparisons and 12 controls replayed successfully. Review confirmed the prior clipping, pixel arithmetic, aliasing and dispatch scopes. The existing incomparable-image panic remains tracked.

Previous evidence digest `546e8b53266ff90c840f3b1b35ebb28a8dd1472a85cd61e78f6cc597ac521c8f`.


The initial theorem checked one pixel. Restricting the shared conversion to `List.range (min h 1)` preserved all local theorems. In the compiled witness `2 2 2 1 1 1 1 3 5 42 1 45 0 0 0`, the expected second destination row `[45,45,45,255,45,45,45,255]` became the original untouched bytes `[13,206,184,202,3,98,12,163]`. The repaired theorem covers the full strided output with independent source and destination offsets and exact gray channel replication. It rejects the first-row-only mutation and a channel mutation that leaves the original gray-127 witness intact. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L573) · [Model](../../../../lean/GoLean/Image/Draw/Convert.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 51,192 profiles, including 192 deterministic boundaries and 17,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent in-package control checks two dissimilar source pixels at nonzero destination and source offsets, with unequal strides and untouched backing bytes. The shared control also checks the Lean result at the mutation witness. [Comparison](../../../../difftest/image/draw/convert/check.go) · [Reviewer control](../../../../difftest/image/draw/convert/review-cmyk-gray/main.go)

```sh
make diff TARGET=image/draw PACKAGE=image/draw SYMBOL=drawGray
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed on the current tree. The existing verdict applies to the inputs and observations in the registered claim.

[Model](../../../../lean/GoLean/Image/Draw/Convert.lean) · [Comparison](../../../../difftest/image/draw/convert/check.go)

Previous evidence digest `010700680efbda4d2a4137de0984100cfdd24b6a956924d627cd5fbbc9a62b42`.
