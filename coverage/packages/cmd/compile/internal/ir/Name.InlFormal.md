# Independent review of `cmd/compile/internal/ir.Name.InlFormal`

**Verdict: FAITHFUL**

The getter reads bit 9 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `58a7cea9b926f7e2c8c4cdd66adc82213e25d5411044728da88e426e7aa79dba`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `85d3170206a5fd530e8b290fd76d5b53bad2997517d965802fc418ba1b5cf409`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `f3f6cc41c83a650ac5155a3363d94098d554332e5b4d171886ffe0263ca336f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca92c677e3dafef28388c249c1c8a02d637d98f4f6ef92d9297a31b0a57e9be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d394d59aa4170a603e6da69fe2b52639c3e30ed2b7430f111a808d0eed839a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60439b16e832e3534275d2e8c6a583aaf0b297a74254d171c0e65b115966e64a`.
