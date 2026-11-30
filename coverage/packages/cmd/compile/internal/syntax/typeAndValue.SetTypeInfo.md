# Independent review of `cmd/compile/internal/syntax.typeAndValue.SetTypeInfo`

**Verdict: FAITHFUL**

Reviewed author commit `536b42c` against pinned Go 1.27.0. Replaces stored type identity, constant value and raw flags without touching other name metadata. The native overlay compares both position base identities, exact name bytes, and the original metadata of a distinct receiver. Lean uses opaque metadata tokens. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 65,536 deterministic cases covering all 16-bit metadata words on darwin/arm64. Four independent fixtures reject seven incorrect observations, including conflating equal-coordinate position bases, truncating raw name bytes, and clearing flags on a position update. Parsing and type checking remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/name-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/name-meta/review`.
Evidence SHA-256: `0a525d746552758eda587b100a3a4182b2dd825af8699d50a68bdcd26fadb4d0`

## Independent review, 2026-11-28

The setter replaces the whole stored type-and-value record without editing the enclosing name or position. The control rejects substituting a different type identity and constant token.

The pinned same-package Go overlay and Lean matched 65,536 metadata rows under Go 1.27.0 on darwin/arm64. Four reviewer fixtures passed and seven altered field observations were rejected.

The preceding digest was `65af78dc99518fab27af110e54db728ca2a0cc84366fec042ea5ed32d28151d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2a298f78c87599400a8c36bafcfaa6285df18a7d8f84bac32309603fd593da`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
