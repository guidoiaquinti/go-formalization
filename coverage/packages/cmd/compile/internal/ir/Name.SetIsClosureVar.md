# Independent review of `cmd/compile/internal/ir.Name.SetIsClosureVar`

**Verdict: FAITHFUL**

The setter changes bit 5 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `5cd5bf5f2ff0c630c557dec307cdf9972d67bf239401da13baf4c30e36fcd040`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb1166557faa0a3efa1ba629716d1f9e52b0e22372773b689c8c2df9f53b07f0`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `491c43150f345e5c2af59946b319f384e3310c1d27417feff0fe82b67720df37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f143b7f7a8503921d6c77c1c558a104b2cf41dc76b13124d7bda990dfdefa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae3c515849428f460ab9f4e979d29f41380e2b4e629bcf96b9c8443358ee0a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9cfaf6a5168a7dff050ea6c7b025a01bb0431374613a844426f8b6e3f7550c`.
