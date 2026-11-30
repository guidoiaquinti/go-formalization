# Independent review of `cmd/compile/internal/ir.Name.SetInlLocal`

**Verdict: FAITHFUL**

The setter changes bit 10 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `28671b56e56784207acc31e7150168d0685bd1b476031e73b6bc8f3a62037c71`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c3bfdade489dbc1d3b15d5716fb8847686492cd80cce0a7662f51af058c6052f`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `d36da9626c229a22d6234542c8195b7ad5f959ce0368939d71ace0fb39f4ba85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50220716740bc5851e55979c2688ab70278f63c4b6a47951647c306838373141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fb3001006675bc5276b75e15ddacff0caa3c281505fd659582ec48c700f51a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b322427713dd83e67efdc394271096d3c1dade73fda3fcaa576e3bb4c2ff48b8`.
