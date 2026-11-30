# Independent review of `cmd/compile/internal/ir.miniExpr.SetTransient`

**Verdict: FAITHFUL**

Evidence SHA-256: `4497d41ad46a02af5ff6bae5d67580c6ea095b6ca0bcdc0ecc02d48992a0cf21`

This concrete Go method forwards its pinned mask to bitset8.set, which sets or clears only the selected bit. The model theorem proves preservation of every other bit, and the control rejects changing the adjacent bit, ignoring false, or clobbering other flags in 384, 128, and 508 paired rows, respectively. The pinned same-package fixture covers all 256 bytes for each getter or marker and all 512 byte and Boolean pairs for each setter. The shared Lean executable and control compare all 512 pairs.

The reviewer control passed under Go 1.27.0 on darwin/arm64. Run it with `go run difftest/cmd/compile/internal/ir/expr-flags/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
