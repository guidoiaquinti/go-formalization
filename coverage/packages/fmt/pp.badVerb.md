# Independent review of `fmt.pp.badVerb`

**Verdict: FAITHFUL**

I checked Go 1.27.0 `fmt/print.go` lines 374–392 against the [Lean model](../../../lean/GoLean/Fmt/ArgumentDiagnostics.lean) and [comparison](../../../difftest/fmt/argument-diagnostics/check.go). The source sets `erroring` while it writes the diagnostic and clears it afterward. The registered output theorem covers the concrete, reflected, and absent cases and returns the final state with the exact bytes. The comparison checks both the bytes and final state. A named string with a panic-on-call `String` method exercises suppression of method dispatch while reporting the diagnostic. Lean uses type names and rendered value bytes as inputs.

The comparison passed 60,076 rows on Darwin arm64. It used 76 fixed UTF-8 boundary and prefix cases and 20,000 randomized rows per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`.

I made the concrete-argument branch require an invalid reflected value. A concrete integer 42 paired with reflected true then produced `%!界(bool=true)` after prefix bytes `ff 3a` and failed the diagnostic property. The [reviewer control](controls/ArgumentDiagnostics/main.go) passed all five diagnostic properties against the real source. Each of the five isolated source mutations failed exactly its corresponding property.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/fmt/argument-diagnostics/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/fmt/controls/ArgumentDiagnostics/main.go
```

A second independent reviewer rechecked the pinned Go implementation and the theorem after the documentation package evidence changed the shared fingerprint. The comparison passed all 60,076 rows, and the control rejected each of the five mutations only at its corresponding property.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `26aa7d45d9bc537f5bbe044bd1c31a9cda14b0f5b1c1889262531e80d13801a9`
