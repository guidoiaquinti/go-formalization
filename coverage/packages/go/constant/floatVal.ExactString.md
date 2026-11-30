# Independent review of `go/constant.floatVal.ExactString`

**Verdict: FAITHFUL**

Evidence SHA-256: `9a60a412ece154a53c36475d9fbf529377bdba8e844dc71b5ff5b7031ff45e5a`

The Go method delegates directly to big.Float.Text with fractional hexadecimal format and precision zero. Lean invokes the matching fractional hexadecimal model and proves negative zero is rendered as -0. The reviewers check signed zero, negative infinity, a literal negative exponent and the exact rendering of a value too small to survive the conversion observers. The control rejects replacing fractional hexadecimal output with decimal and discarding the sign on zero. The sampled differential matched 80,093 private floatVal renderer observations on darwin/arm64.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Differential samples used seeds 17, 2718 and 65537. Run it with `go run difftest/go/constant/float-observers/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
