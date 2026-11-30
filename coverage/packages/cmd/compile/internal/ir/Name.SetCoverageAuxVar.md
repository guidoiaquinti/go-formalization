# Independent review of `cmd/compile/internal/ir.Name.SetCoverageAuxVar`

**Verdict: FAITHFUL**

The setter changes bit 13 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `c40307ab75eb62c6991380eae7ea67ecec37bf59f46d59c8df6b5e1ae2007476`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0dc5ac304437c3bc3595da9d65af67295d8e4fbfc9e481ef1df1c098e771755e`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `54a17985ff12f0b1be8940bc53fcf17e1e8e9ac3ab9e04a5fb8099d1f6d9e107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a6f8c3498039980f1393d6dbfd37202519a7a471f8183358684cce321df5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88319477d7e5078c909d88a6cc1fa9dcdf80da2b240e943be866c0684c3c6430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87eb5e5062336c7032ce875df273306a593b7e70f6c57a4f8dfbbf20c7c1d178`.
