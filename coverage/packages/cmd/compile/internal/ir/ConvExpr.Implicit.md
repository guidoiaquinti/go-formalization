# Independent review of `cmd/compile/internal/ir.ConvExpr.Implicit`

**Verdict: FAITHFUL**

Evidence SHA-256: `b1da4d1c2c461d7eeddd8fe22479c9174441d970cb998578a3adf4337b7a6a6b`

This concrete Go method tests exactly the pinned mask without writing the flag byte. The model theorem equates the returned Boolean to the selected bit. Testing the adjacent bit fails 256 paired rows. The pinned same-package fixture covers all 256 bytes for each getter or marker and all 512 byte and Boolean pairs for each setter. The shared Lean executable and control compare all 512 pairs.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Run it with `go run difftest/cmd/compile/internal/ir/expr-flags/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
