# Independent review of `internal/saferio.SliceCapWithSize`

**Verdict: FAITHFUL**

## Current revalidation

The arithmetic proof expresses the product validity test independently with an exact multiplication. The control checks the precise cutoff, ordinary fitting capacities, and the minimum capacity after clamping. The current comparison passed 60,094 sized profiles. Both target comparisons and both reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `dd1641cbc65fafef269f8ee4f73cc46f875535242a2066dc5e34b637b389da01`

## Earlier revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. Both comparisons and both controls passed, covering 120,017 read profiles and 120,144 capacity profiles.

Previous evidence digest `6e8b4d234c49d377088a06d8e8250a89608eeb47c8cd711333c2cc389323ae28`.


The current Go 1.27.0 darwin/arm64 replay passed 60,094 sized profiles within the 120,144-profile shared comparison and passed five direct sized fixtures within the nine shared controls. The 94 sized boundaries accompany 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixture with one-byte elements and count 10,485,761 expects 10,485,760, distinguishing an implementation that delays the clamp. The exact-product theorem covers the overflow guard before applying the cutoff.

The repaired theorem uses an unbounded product to characterize the uint64 validity guard rather than repeating the implementation's division. It independently fixes the 10 MiB cutoff, preserves the count at and below the cutoff, and fixes the clamped quotient and minimum of one. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/saferio/io.go#L111-L125) · [Lean model](../../../../lean/GoLean/Internal/Saferio/SliceCap.lean)

The differential check passed all 120,144 shared profiles, including 60,094 direct sized cases, on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The shared reviewer control passed nine cases, including five direct sized cases. Those cases check a fitting count, the cutoff and its neighbors, and a quotient rounded up to the minimum capacity. No slice allocation occurs at these capacities. [Comparison](../../../../difftest/internal/saferio/slice-cap/check.go) · [Reviewer control](../../../../difftest/internal/saferio/slice-cap/review/main.go)

The earlier review was **HOLLOW**. Raising the cutoff to 11 MiB formerly passed the proofs and failed profile 20. Adding one to the fitting positive-size count formerly passed the proofs and failed profile 14. The repaired arithmetic theorem rejects both mutations; the exact controls include the decisive ordinary inputs `(1, 10485761)` and `(2, 12)`.

The native comparison exercises the host int width. Allocation is outside scope.

```sh
make diff TARGET=internal/saferio PACKAGE=internal/saferio SYMBOL=SliceCapWithSize
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/saferio/slice-cap/review
```

On the refreshed package baseline, the capacity model and control exercise the same claims and boundaries. The shared scoped replay again passed all 120,144 profiles and the nine reviewer controls.

Previous evidence digest `6bf779b7157a64567a99b5591e63ba52b5dd8e7955bd5faf98fc99a51100a20d`.
