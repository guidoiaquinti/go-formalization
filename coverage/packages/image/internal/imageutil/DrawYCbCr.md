# Independent review of `image/internal/imageutil.DrawYCbCr`

**Verdict: FAITHFUL**

Evidence SHA-256: `01fc7ca4e27e79731dcd93a1dd6fcb51f0d11c50026df34d3fbe8c6eb5389b37`

The Lean proofs cover opaque RGB conversion at the translated source coordinates, unchanged pixels outside the rectangle, and preservation of the destination for unsupported ratios. The Go comparison uses YCbCrAt and YCbCrToRGB as a reference and compares the entire destination buffer, including padding. The model assumes disjoint, well-formed planes and bounded coordinates.

The comparison passed 51,000 profiles on Go 1.27.0, Darwin arm64, using math/rand seeds 17, 103, and 2027. The native control checked a translated grayscale pixel, its neighbors, padding, and rejection of ratio 411. It rejected a mutant that used the source minimum as the origin.

[Model](../../../../../lean/GoLean/Image/DrawYCbCr.lean) · [Comparison](../../../../../difftest/image/internal/imageutil/drawycbcr/check.go) · [Control](../../../../../difftest/image/internal/imageutil/drawycbcr/review/main.go)
