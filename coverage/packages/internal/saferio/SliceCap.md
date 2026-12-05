# Independent review of `internal/saferio.SliceCap`

**Verdict: FAITHFUL**

## Current revalidation

The generic model forwards the supplied ABI size to the sized arithmetic. The control distinguishes exact element-size forwarding from always forwarding one. The current comparison passed 60,050 generic profiles. Both target comparisons and both reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `4731a07345cabbdd5e40e10c4890b350c50ca1a78586891f08f759185373b85e`

## Earlier revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. Both comparisons and both controls passed, covering 120,017 read profiles and 120,144 capacity profiles.

Previous evidence digest `71f5f29b78cf466ba1f5db9c7a61c81c526a0b7014b1ea206a6b77455bc00845`.


The current Go 1.27.0 darwin/arm64 replay passed 60,050 generic profiles within the 120,144-profile shared comparison and passed four direct generic fixtures within the nine shared controls. The 50 generic boundaries accompany 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. At count 3,500,000, the direct three-byte type fixture expects capacity 3,495,253. Forwarding size one would preserve the entire count. The model theorem quantifies over the supplied ABI size.

The generic declaration forwards the count and the ABI size of its element type to the sized helper. The theorem preserves those exact arguments for every projected element size and count. The comparison instantiates genuine Go types rather than calling only the sized helper. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/saferio/io.go#L126-L132) · [Lean model](../../../../lean/GoLean/Internal/Saferio/SliceCap.lean)

The shared comparison passed all 120,144 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64, including 60,050 direct generic profiles. Four of the nine shared Go–Lean controls exercise generic zero-, one-, three-, and eight-byte elements. Substituting size one disagreed on two controls and broke the forwarding theorem. [Comparison](../../../../difftest/internal/saferio/slice-cap/check.go) · [Reviewer control](../../../../difftest/internal/saferio/slice-cap/review/main.go)

This review covers argument forwarding with the ABI size supplied as input. The sized helper's arithmetic is reviewed separately.

```sh
make diff TARGET=internal/saferio PACKAGE=internal/saferio SYMBOL=SliceCap
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/saferio/slice-cap/review
```

On the refreshed package baseline, the capacity model and control exercise the same claims and boundaries. The shared scoped replay again passed all 120,144 profiles and the nine reviewer controls.

Previous evidence digest `d3e231552117505f28f3aded6a6fcf74d3a65597840f126b1fec6f78117456da`.
