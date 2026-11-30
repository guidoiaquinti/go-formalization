# Independent review of `go/types.Alias.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Follows alias links to the terminal type and returns its underlying type identity. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `0bfae9cd49f11aac6998121957373940b61e7f6ed908f426b8148749d7537aec`

## Independent review, 2026-11-28

The source follows alias links and then resolves the underlying type. Returning the immediate aliased identity fails the alias-chain fixture. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `c12b4d49c61fe3c5575c4cdd79de84c4c4aa6a6273d5dcf2c10d098cc7663af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70449291b24fc76456124fd713b3094f81a64df2f24a17814d96ad576934ece0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af6c961e99eec1263eb8761f9446310b70d46aca8b542b261be8d376b6eb435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861c1d079f2593fc1d64ebedc9d8d5d2786e5d0566c0fea0691ad6e3a89517bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1cbbc5f05e50bec57c2ee4fd88f425db8ef0a08b5a5db876b84f2dace6eb42`.
