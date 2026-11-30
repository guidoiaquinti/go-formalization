# Independent review of `cmd/compile/internal/syntax.node.SetPos`

**Verdict: FAITHFUL**

Reviewed author commit `536b42c` against pinned Go 1.27.0. Replaces the stored position while leaving other name metadata unchanged. The native overlay compares both position base identities, exact name bytes, and the original metadata of a distinct receiver. Lean uses opaque metadata tokens. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 65,536 deterministic cases covering all 16-bit metadata words on darwin/arm64. Four independent fixtures reject seven incorrect observations, including conflating equal-coordinate position bases, truncating raw name bytes, and clearing flags on a position update. Parsing and type checking remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/name-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/name-meta/review`.
Evidence SHA-256: `cea1a7aea9c129a4283512c8e9adc239d11c41a9f77c632a28fc8372d172b076`

## Independent review, 2026-11-28

The method replaces only the stored position. The control rejects leaving the old position and clearing the type, constant and flag fields on assignment.

The pinned same-package Go overlay and Lean matched 65,536 metadata rows under Go 1.27.0 on darwin/arm64. Four reviewer fixtures passed and seven altered field observations were rejected.

The preceding digest was `aba229088a5bbcd6c969ce45692a93e905281112287752a7d6da6d23d7db2a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f968efb1859897d672813512f613ec207c6e48cadbaeadab9a0b71546250bf9c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
