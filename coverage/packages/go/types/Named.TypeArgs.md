# Independent review of `go/types.Named.TypeArgs`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns nil for an origin and the exact ordered argument identities for the instance. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `0add2efd174e7b8414add8b3e884d450fb8f47c08f3795b7e0438c56a3b9ecf7`

## Independent review, 2026-11-28

The source returns the stored ordered instance arguments and no argument list for an origin. The control rejects rearranging concrete argument identities. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `bb92829bcbb05a36849ccbd09e87fa6c9e1a71774120e21de62d6e0c135b2cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1b6c04a1c908e7c12ce6c0b939707a69ff320969218ca51bfd8ee93b2d4269e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d29f76f8f4f36f9d5d3ad9f0aee3de2e953af75d8dd8b7634005b519c77d9ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b282cedaa8b5f1834bf9d4c9ec9d3673c9030e5180525de1f7eb91d7f862ace3`.
