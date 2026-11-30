# Independent review of `cmd/compile/internal/syntax.typeAndValue.GetTypeInfo`

**Verdict: FAITHFUL**

Reviewed author commit `536b42c` against pinned Go 1.27.0. Returns the stored type identity, constant value and raw flags. The native overlay compares both position base identities, exact name bytes, and the original metadata of a distinct receiver. Lean uses opaque metadata tokens. The registered theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 65,536 deterministic cases covering all 16-bit metadata words on darwin/arm64. Four independent fixtures reject seven incorrect observations, including conflating equal-coordinate position bases, truncating raw name bytes, and clearing flags on a position update. Parsing and type checking remain outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/syntax/name-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/name-meta/review`.
Evidence SHA-256: `4a92db20fae5b19344205e1e06d616d728bccb8e1b0c889880faae0f7c866e91`

## Independent review, 2026-11-28

The source returns the stored type identity, constant and flag byte pattern. The control rejects a getter that drops the flags.

The pinned same-package Go overlay and Lean matched 65,536 metadata rows under Go 1.27.0 on darwin/arm64. Four reviewer fixtures passed and seven altered field observations were rejected.

The preceding digest was `af6ebb4c9aa7d2987b0acee387fbc6f7b36f105cd653825e01adebeb871cbba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3afb41db42673d305d814ec973ee69abedb11620a68825e70b6ac075ce1e0189`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
