# Independent review of `go/types.Named.Obj`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns the declaration type-name identity, using the origin object for a distinct instantiated named type. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `180191630d4140b7f8d883c4b7230a8fd3a6826b1a84beff02f5c2318fe30ad4`

## Independent review, 2026-11-28

The source returns the type-name object of the origin. The instantiated fixture distinguishes the synthetic instance object. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `d7d28f5528b03984468fb9768d51dda41f24af30def68acc36e4c82325660912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45feabcbcde79b3194f7970177f994c81354edc47cb170e0365a1e561006e8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f319d776ae0500d68703f2a7bc9ccc75b2048b5a71273b7702662fbec0ff5a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf4b95897f7033599d8f03697098c7a3198ff6873434b240ddfb1bac284648f`.
