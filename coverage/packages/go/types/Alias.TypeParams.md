# Independent review of `go/types.Alias.TypeParams`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Returns the stored type parameter list with nilness and ordered parameter identities preserved. Instances share the origin list. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `6f86a1d3b4e569f2a65324807829c5943ee3046a68c85a4ab0b05d907e32e8bd`

## Independent review, 2026-11-28

The source returns its stored parameter list. The native check compares list identity across the origin and instance. Dropping the list or reversing its order fails the literal controls. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `584a4ad542bf58863c8add7bc3f965adff8819b5a492ecc53d7c3b4d080cb836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ed7304864048eb3ba319d0cafe03f5b80f96dd030d3d15708c674a971152ab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50fee4237690ee8299bb4f75bc6657a8dffbacc9c3a7b95c09bc8c2e7b8c73f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf9e1df9c72ca8422424526fefa3242133d4c1aa72c061446986a0b6074d5748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cabdc8d7c7583d088e2029452fff6eb19e0e599c7f63728ea93a5f7bdddfc07`.
