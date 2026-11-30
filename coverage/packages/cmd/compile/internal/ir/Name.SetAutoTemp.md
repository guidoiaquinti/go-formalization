# Independent review of `cmd/compile/internal/ir.Name.SetAutoTemp`

**Verdict: FAITHFUL**

The setter changes bit 3 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `005d794f982bc9047184ab03760a83f021ea88e45a0219484399db4f5f96b236`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7471ac3322103a8589b2501e2e56b71ac479e8e56cefa7fd793c2771f7aeebd9`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `1039f6935584e42c51f92c51df005ce3fd3e734fb6890c602b78a22c678f90b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a6067fb180e41ada837a322cf48fd3edc0fedac5ae6836d33411a1c0df80b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c2900b742be3666fba2882416b240e67bd8f98539b61d35e86bde1bd589f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb54b955eec342b3e3354f4ba1083cdd0fccaf6e3c71a7d368bd96e0e3a8eca`.
