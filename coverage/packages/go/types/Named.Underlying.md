# Independent review of `go/types.Named.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns nil for the supported NewNamed nil initialization and the exact resolved underlying type identity otherwise, including a substituted slice instance. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `2877f9e3e39b00ca0e6e6974810e8db72905c104643ff11823ec0bcbbffcbc68`

## Independent review, 2026-11-28

The source resolves the stored underlying identity, including a substituted instance slice. The control rejects substituting a different underlying identity. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `0b0bcc65dc37f6145197a0fa7cd6254a8929198b5c6b9d93e2e96955a504eed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efcc97642a22f1620249e9fbafab778e7b34e0eb412c993d7096b9d7d4b64cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a30f0701c2bb00679f65f1dcbbd76418117d4002e8c6cfb635b31cf2f92faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aee0d4dca1a29b20d5f174560127f9206d58fd3ec53e5b35c80a7686896d40`.
