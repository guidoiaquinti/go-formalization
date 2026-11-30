# Independent review of `go/types.Alias.Origin`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Returns the original alias identity, or the receiver for an uninstantiated alias. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `dd93e8ac93a1ceb8b3b99f895257238133fc97e80eaf2ef338b4671aeabf7d50`

## Independent review, 2026-11-28

The source returns the stored original alias. Returning the instance instead fails the instantiated fixture. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `fa32fdc766a89b7468c8b30d3c059b8e69600e4acc2f45656c9fba2c6a2c861f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e166b34a7df2e63595d1beb3152a434f5dc68ac57be6d2ab2ab7dc6b3bc85dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621a9d70e0bd829c5081f8baa3550e1ab93d3630480fcd3d1d2db8ad96125e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5dee37cb539958b7ef3ae90eea6fa37b7ed4588bbf71b6fd1c9599c29d100bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39a3aa44a7af23b7dc8b36e5f6b09a1bd1d8250976f944a49d5a1b0eae37149`.
