# Independent review of `go/types.Named.NumMethods`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns the count of explicit methods on the origin, including when called on an instance. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `fc4341bfa94501b124ecae78dc7e5a27d34b8ada71de2d95182125494133ca89`

## Independent review, 2026-11-28

The source observes the method count from the origin, including for an instance. Returning an altered count on a named type with methods fails the control. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `5d4accdbce584bea80e0912343d91e668214de71728b641066d9ce8c7509e9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb088aeb2a95fbc769423a3a27f078b1cb0c6f6a66ded9b553f6e228d748b729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2150765c058ecc9dff7483276c666c6c46cbe6420156f02bdfc358cd00eaeb73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d414b2ba13db8b208ab7842d20de85e78c28cb3b01e365722fc0be469546ede7`.
