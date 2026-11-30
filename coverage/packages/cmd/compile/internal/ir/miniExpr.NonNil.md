# Independent review of `cmd/compile/internal/ir.miniExpr.NonNil`

**Verdict: FAITHFUL**

Evidence SHA-256: `a2581ccf3d8d5b5663b6cf7645d43e08d3a67c4eaa810637fb149956ebf96f3d`

This concrete Go method tests exactly the pinned mask without writing the flag byte. The model theorem equates the returned Boolean to the selected bit. Testing the adjacent bit fails 256 paired rows. The pinned same-package fixture covers all 256 bytes for each getter or marker and all 512 byte and Boolean pairs for each setter. The shared Lean executable and control compare all 512 pairs.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Run it with `go run difftest/cmd/compile/internal/ir/expr-flags/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
