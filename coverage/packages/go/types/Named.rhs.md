# Independent review of `go/types.Named.rhs`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns the stored right-hand side identity for prepared origins and resolved instances. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `0ba949f4e5effe6095bbb1fad4829d1391ca61fb10cf79e06f045d4a68ef1ac8`

## Independent review, 2026-11-28

The source obtains the prepared right-hand side identity. The controls distinguish the original and resolved instance RHS from altered identities. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `5967486a395d3bc82d4711afa6397932f875342073c07d20fc1ac0b7a9b96c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b505a381963c459ccadcf9d97b81a93e1b7adfde436480d21166f85516309d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b264be7d1b23ff06f2c2395c5c943de80fdaa717978baad1e22dbbae8fedf548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c13c71a1d9195339297d7f3c714ceac28dfcda0dd90ffa27ac0b8c048f53de6`.
