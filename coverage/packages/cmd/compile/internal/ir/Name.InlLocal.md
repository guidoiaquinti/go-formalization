# Independent review of `cmd/compile/internal/ir.Name.InlLocal`

**Verdict: FAITHFUL**

The getter reads bit 10 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `203ea02eba0d01ee1c87a3847d2c1aaeef41466abe1a6b7d28ef8a16911dc704`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b20b768a9824802d067d1e8753deaee1ea2e663d6e08b2007aaa0a5ad7188365`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `a0f4b47179ccf64a977f6d6d3fea5eb5c98cd533dcd79115afe142c20b3fe51f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `473ebf4548c754165f5540664c56a17ecdca3358558cffb2c930c17e2914eb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce31486fe555d2931daa778afcb71a0293d3dd0bcd7519b806a0918df4af9617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98164eb252e7bdfe1d43526eb7cf9c5af0f90764abeb44f9944aa07f840b7dc4`.
