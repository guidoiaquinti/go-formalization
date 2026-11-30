# Independent review of `cmd/compile/internal/ir.Name.Used`

**Verdict: FAITHFUL**

The getter reads bit 4 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `65e42e9b4b5a02c9f79af0f00aff28628f11cc7578621c7c49ebba99d1b48d46`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f2263b440125ba61ca2ad29ade905a24b9d95b09fe7aebc6528c1872ebcb5cd`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `8362667d2a8c65150c18861a38f9ab71235984ce12c8857e89b15beca6316989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a049b3945d277d4e8d474a1a6b506e072b06291484e098a5d167f0d16433df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8826f6d0820843b2eb978d480ee074c535ed195028135e364e1979f3f347e1c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c68fcee50a8a6982e0f639c4e1cd2fbb0e2fa95b289405b9f407156dd675c75`.
