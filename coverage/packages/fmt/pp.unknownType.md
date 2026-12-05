# Independent review of `fmt.pp.unknownType`

**Verdict: FAITHFUL**

I checked Go 1.27.0 `fmt/print.go` lines 364–372 against the [Lean model](../../../lean/GoLean/Fmt/ArgumentDiagnostics.lean) and [comparison](../../../difftest/fmt/argument-diagnostics/check.go). The source appends `<nil>` for an invalid reflection value and delimits a valid value's type string with question marks. The two registered theorems give the complete buffer in both branches. The comparison exercises invalid values, valid nil pointers, interfaces and maps, integers, and byte arrays with lengths from 0 through 32. It treats the reflection type name as an input to Lean.

The comparison passed 60,076 rows on Darwin arm64. It used 76 fixed UTF-8 boundary and prefix cases and 20,000 randomized rows per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`.

I made the valid branch write `<nil>` in place of its type string. A valid reflected `int` with prefix bytes `ff 3a` produced `?<nil>?` after the prefix and failed the type diagnostic property. The [reviewer control](controls/ArgumentDiagnostics/main.go) passed all five diagnostic properties against the real source. Each of the five isolated source mutations failed exactly its corresponding property.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/fmt/argument-diagnostics/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/fmt/controls/ArgumentDiagnostics/main.go
```

A second independent reviewer rechecked the pinned Go implementation and the theorem after the documentation package evidence changed the shared fingerprint. The comparison passed all 60,076 rows, and the control rejected each of the five mutations only at its corresponding property.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `6b50ac93ecdf88e4fade9755a4a46abf04f8b9babcb10cf88d4bbdab00a8582b`
