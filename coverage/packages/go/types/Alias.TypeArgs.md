# Independent review of `go/types.Alias.TypeArgs`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Returns nil on a non-instantiated alias, or the exact stored argument identities in their original order for an instance. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `29ba568dde98e39aa8e326a008267d5865f39e09f8a485a0ed262b6b0c8e187a`

## Independent review, 2026-11-28

The source returns its stored argument list and preserves instantiation order. The control rejects rearranging the concrete argument identities. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `02e476f3267d816eb7176d9d1c1340757b248db0d00f9ee18357e72b44050983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53495df6e3303d5d7af41e38863da49c095fe8a4d4f317e146a5196798e9a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b8fb367b4edce4b2a22aa6334fd7ad647702b1dd56696283793bcf876e7278d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df958461d4c420c146118e824788ffe8f15f76d8b0d22abb1f923bd90edea3c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3bd00d988cdb0d32d5d6773baba9509e7f4db20f9af84668f42c58e685345ee`.
