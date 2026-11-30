# Independent review of `cmd/compile/internal/ir.Name.SetInlFormal`

**Verdict: FAITHFUL**

The setter changes bit 9 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `0d64501e1c9b6c761dd0ad571b03ccf9c16a35f54dd6183396e4f096e8c1815a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3cec77c9a3afe81b69412613c62e7a5cd8f198482beab623c7453ba883baf7db`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `acf92cd8f1f7ed0e0ef27a8626db275e6c97fb8dc0880d6c066bf0ea3c3c03d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca9999c121f60ad97c3aa098f4a24f29a340705f02b8cba19c11ccd452d994b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f9d82a6642a63d7f8a1347347c0468995cf12798f4676adcefa7c4ddc28800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d431580778798bf24ba923a1e9f6542dd3d02e3a7d8eee96fc33e6632f90e1d`.
