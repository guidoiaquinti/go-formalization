# Independent review of `cmd/compile/internal/syntax.node.Pos`

**Verdict: FAITHFUL**

Reviewed author commit `536b42c` against pinned Go 1.27.0. Returns the exact stored position. The native overlay compares both position base identities, exact name bytes, and the original metadata of a distinct receiver. Lean uses opaque metadata tokens. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 65,536 deterministic cases covering all 16-bit metadata words on darwin/arm64. Four independent fixtures reject seven incorrect observations, including conflating equal-coordinate position bases, truncating raw name bytes, and clearing flags on a position update. Parsing and type checking remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/name-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/name-meta/review`.
Evidence SHA-256: `e7d1c14b1f2ba32d18ad36d2dd36e12891997c5c195ddc61af245c4b4d83fe42`

## Independent review, 2026-11-28

The method returns the stored position and its associated base identity. The control distinguishes returning a different fixture position.

The pinned same-package Go overlay and Lean matched 65,536 metadata rows under Go 1.27.0 on darwin/arm64. Four reviewer fixtures passed and seven altered field observations were rejected.

The preceding digest was `0c284f708676831092357a1ce7c0c622df99753d9d12217ce5ff0af31b8bfe2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110dd8422382aba0de1cd73082d6cc7821ef5e31c1ab55430630338cdd807c9d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
