# Independent review of `cmd/compile/internal/ir.Name.NonMergeable`

**Verdict: FAITHFUL**

The getter reads bit 15 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `76b342494bccc2b504270622f974aa6ae04e538d36770c75ad0c82b5768b1344`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `11b32772431768456b662a75a28b48f6a1bfd92ef3ffac234695573c97cec8f3`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `71e128d7ba9d3cc0c94f67a4b06bccd4d6f139729e73fb7647ca321b7fc2d19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aba7ae5e2124d8fa29c2d059f142c7ef895dd83429756e8d3ea65d934495b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e304bc23c13eaed24de7118f58e77bfc7816582b6ca2e3d0241ce9bb795e271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0f6cd31eb869467b013c50127fe76ede686727e0f450c038501e1094463e9d4`.
