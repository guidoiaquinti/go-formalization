# Independent review of `cmd/compile/internal/ir.Name.SetUsed`

**Verdict: FAITHFUL**

The setter changes bit 4 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `d1b09dc7c21172ba701d0d7021d2e40ba56e0df177590d4250218f3e6209e44d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5a392f05644594dacdd407d2d396905fca7265380ab4a400f0d762845e7d327`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `1777a6782e1e4eef246205c2b12f4d2ff7e4c2d68fdd6ed1aecc9e8b2e27ffc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fba7ce19505486458cd56e675bef2ca818b52cfe4c99c13c6232c353936ab94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8c8e4ce4ca6e5e192a757da97c8d0cbf62a58599e40d4163199a7b3f7ba10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d59abb99ddafc23d653a7317a3edb8d4c302a7e1d2c74fcf8ce980f2a4be08`.
