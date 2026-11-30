# Independent review of `go/types.Named.Origin`

**Verdict: FAITHFUL**

Reviewed author commit `fb53242` against pinned Go 1.27.0. Returns the receiver for an original named type and the original named type for an instance. The native overlay compares pointer identity, while Lean represents it with tokens. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on all 222 rows in the registered finite domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations. They distinguish the nil initial type, the resolved RHS and underlying pointer, origin versus instance metadata, ordered type argument and parameter identities, and explicit method counts. Arbitrary type resolution and method expansion remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/named-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/named-meta/review`.
Evidence SHA-256: `464fb0d053d4933b2ecd73292dc578755b59023d6a1643e50be68d4eb8b14656`

## Independent review, 2026-11-28

The source returns the original named type after instantiation and the receiver itself for an origin. Returning the instance fails the identity control. The pinned native and Lean checks passed 222 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `75bfe580d92df457627873bb71aa8269fa63121cad797c0e92116a79c4fd2d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f9ff349ddfbdaa536bcd8a90ae62b5c4aae611b9558573c77e6ce2e4a92a03d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6de6408026b51268c50de64e02a58ed3439dc8f3cd0686101d4e2c325064bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4868480f2e6ff75b90e1ec501dd60be4fbb59fa087a57c7ab4099599cc920510`.
