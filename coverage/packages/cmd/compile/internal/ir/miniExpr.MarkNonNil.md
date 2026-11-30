# Independent review of `cmd/compile/internal/ir.miniExpr.MarkNonNil`

**Verdict: FAITHFUL**

Evidence SHA-256: `a2c41e06be8ecf7aae38608286fcfb509cb92f8a50348ef834fd8bee1a75ab4e`

Go assigns bit zero via OR and leaves all other bits unchanged. The model theorem proves the resulting byte bit by bit. The control rejects toggling in 256 paired rows and writing a constant one in 508. The pinned same-package fixture covers all 256 bytes for each getter or marker and all 512 byte and Boolean pairs for each setter. The shared Lean executable and control compare all 512 pairs.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Run it with `go run difftest/cmd/compile/internal/ir/expr-flags/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
