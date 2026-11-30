# Independent review of `cmd/compile/internal/ir.Name.Addrtaken`

**Verdict: FAITHFUL**

The getter reads bit 8 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `939e9d7feb475469bf3dfde490cb338ac0c76fab7216cea7e267b26bcf9cddee`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f372891efc19e1a309993185049ea84daecd19a124df69b4cd694f58573a42b9`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `6327089eec6ba2afb2550f222a5912be80c1b31ea141f54635c6a4a332dc5ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697ce95766b22402b80d7b7ec220da6f410cb6bacc72a4b9e8c87c8c9deaf115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5565739161a5539a7f51637e07b15b9472f90a7de95c466dee6e92d65f32dba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2895d2beb6a451a127e48a6dac058039270c1848400ca1c5d19ec32e437c59b0`.
