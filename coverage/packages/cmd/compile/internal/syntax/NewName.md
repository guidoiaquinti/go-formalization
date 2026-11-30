# Independent review of `cmd/compile/internal/syntax.NewName`

**Verdict: FAITHFUL**

Reviewed author commit `536b42c` against pinned Go 1.27.0. Allocates a fresh Name retaining the supplied position and name bytes, with zero-valued type information. The native overlay compares both position base identities, exact name bytes, and the original metadata of a distinct receiver. Lean uses opaque metadata tokens. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 65,536 deterministic cases covering all 16-bit metadata words on darwin/arm64. Four independent fixtures reject seven incorrect observations, including conflating equal-coordinate position bases, truncating raw name bytes, and clearing flags on a position update. Parsing and type checking remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/name-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/name-meta/review`.
Evidence SHA-256: `15a9e74dcbabf1ecda26100844750e8e3e7d9fdce670f6f5c87ae3ad2dd08d30`

## Independent review, 2026-11-28

The constructor allocates a new Name and writes the position and raw string bytes while leaving type metadata at zero. The pinned native fixture checks identity. The control rejects truncating the input at its first zero byte or initializing metadata from another record.

The pinned same-package Go overlay and Lean matched 65,536 metadata rows under Go 1.27.0 on darwin/arm64. Four reviewer fixtures passed and seven altered field observations were rejected.

The preceding digest was `29eab71410d30f22469a02fc8cbb2e6fe9fd6bca2de5540eebde5882937e05fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b41684fe6f630b27db896bb9c38715a585b62519f3ed1fdeb177ec61d1929a3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
