# Independent review of `cmd/compile/internal/ir.Name.SetAddrtaken`

**Verdict: FAITHFUL**

The setter changes bit 8 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `9cc9c3848fd25a0910680d7e898a193b81023758aeecc2645e49fd664b574fcb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d04ad981dc8e84f62597a01db5dc843db44e3134164f211c11c3cf4d77e6988`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `588d4706d4b646fd5e3afc31f350707524dc6434ec3a87e479a262546a37d2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0765cfe9ceb8f9b370d84e545add6f13a6e763adb21849b1a4ff5459cb18760f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `176feaeef4d6573ed8fb8648636ecaec233f8049f0f7dd4fb22ca3163f90f29a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb89235b37ec8a74a4f1fd7ab8ab37f36cdec23d2ce72feb45a868059593dec`.
