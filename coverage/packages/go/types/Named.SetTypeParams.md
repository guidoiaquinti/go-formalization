# Independent review of `go/types.Named.SetTypeParams`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Retains the supplied fresh parameter identities and assigns sequential indices. Nil and empty inputs yield an absent parameter list. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `0479cced1f0b1ee2a5058fd5e1554810bb18d4f3937f315efe64efabcc5faf78`

## Independent review, 2026-11-28

The source populates its parameter list by binding the fresh inputs in order. The control rejects preserving the original unbound indices. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `75fc2b8df54e81ce4b425c51cd49254a884637890d9a6939b79e4fae269882c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18bd7380ed43690673844503aa6e3c5c889553df33d02e0ad65eaa7ea87d452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f04ce436d5db3007225729d19ddfdf467cedde053b5260d8aa90f239356efba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426bb943df943c9e93183473100ca73fce6a841e68204745a85884f0cd14e781`.
