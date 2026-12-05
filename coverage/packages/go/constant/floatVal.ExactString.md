# Independent review of `go/constant.floatVal.ExactString`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FloatObservers.lean) · [Comparison](../../../../difftest/go/constant/float-observers/check.go)

Evidence SHA-256: `e7eb63177ac5f048e77dbf51bdbd3775ae8a3b4e740d6cd4f174e40feaf79d2e`

The Go method delegates directly to big.Float.Text with fractional hexadecimal format and precision zero. Lean invokes the matching fractional hexadecimal model and proves negative zero is rendered as -0. The reviewers check signed zero, negative infinity, a literal negative exponent and the exact rendering of a value too small to survive the conversion observers. The control rejects replacing fractional hexadecimal output with decimal and discarding the sign on zero. The sampled differential matched 80,093 private floatVal renderer observations on darwin/arm64.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Differential samples used seeds 17, 2718 and 65537. Run it with `go run difftest/go/constant/float-observers/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
