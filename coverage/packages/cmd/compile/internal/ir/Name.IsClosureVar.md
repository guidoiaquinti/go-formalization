# Independent review of `cmd/compile/internal/ir.Name.IsClosureVar`

**Verdict: FAITHFUL**

The getter reads bit 5 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `479a25af33d3173f217a1a92166e896198f88114a54cc5dc9a6963f63f2f80c9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6ee72d5245f46503ec571a01536f2fa3793198928a43c6a510a94f4e28435b2b`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `23258414c3e7b4de9713177fabcfca54972014c3b5f24c3e1d60948f5f0758b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7f2265289d1eb396688c3a2b98aeb57bd6f1794703bd53040d4156e03d0e9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04f6010d203f2fd05afcc12b0759375d2b48fecd096d48139a3ec32d44df348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f7836244f31ce0071f57df013e95cef6838d8c6cfc14577eb1fde683d706a3`.
