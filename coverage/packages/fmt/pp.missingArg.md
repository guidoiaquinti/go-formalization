# Independent review of `fmt.pp.missingArg`

**Verdict: FAITHFUL**

I checked Go 1.27.0 `fmt/print.go` lines 1001–1005 against the [Lean model](../../../lean/GoLean/Fmt/ArgumentDiagnostics.lean) and [comparison](../../../difftest/fmt/argument-diagnostics/check.go). The source writes the percent-bang marker and the rune, followed by the missing-argument suffix. The registered output theorem gives the entire byte list as the original buffer, the marker, the rune encoding, and the suffix. The comparison checks those bytes, including replacement encoding for invalid runes.

The comparison passed 60,076 rows on Darwin arm64. It used 76 fixed UTF-8 boundary and prefix cases and 20,000 randomized rows per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`.

I replaced the missing-argument suffix with the bad-index suffix. For prefix bytes `ff 3a` and rune `界`, the source mutation produced `%!界(BADINDEX)` after the prefix and failed the missing-argument property. The [reviewer control](controls/ArgumentDiagnostics/main.go) passed all five diagnostic properties against the real source. Each of the five isolated source mutations failed exactly its corresponding property.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/fmt/argument-diagnostics/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/fmt/controls/ArgumentDiagnostics/main.go
```

A second independent reviewer rechecked the pinned Go implementation and the theorem after the documentation package evidence changed the shared fingerprint. The comparison passed all 60,076 rows, and the control rejected each of the five mutations only at its corresponding property.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `11fdf68f4c32a81519cac7c372a6d748d40aee6c92e33e96ac0b199b3e96d794`
