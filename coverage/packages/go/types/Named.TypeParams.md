# Independent review of `go/types.Named.TypeParams`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Preserves the exact stored parameter list identity, shared by an instance and its origin. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `22482f3bfe6d796b0ed1bc30d53d1c7168e895d5cb665364fd4e8797a6ce707f`

## Independent review, 2026-11-28

The source returns the parameter list from the unpacked metadata. The native replay checks shared origin and instance list identity. Omitting the list fails the literal case. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `bc289b2cd2755aae201a6ed41bc463af5d1c6ce0336795849f792fcdf0cd97bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b351ebf59e88d2e86627aad14e87f7d4df7f182fdb19f9acbe8c3b25d9f0d23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c115e0b81ef4f6fb363223f8be491ccb05ff0a8873a3d9b9d936ae6d54bb7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb39a610472d29a0a93947e94d19676936cfb6e8b3ec430d8d95348ac38dd7f7`.
