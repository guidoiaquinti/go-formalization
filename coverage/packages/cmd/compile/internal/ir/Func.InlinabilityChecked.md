# Independent review of `cmd/compile/internal/ir.Func.InlinabilityChecked`

**Verdict: FAITHFUL**

The pinned getter reads bit 6 (word mask `0x0040`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `11181b4439dd7c5f168e9486d9f31de0671b51c5a2e50b80c57499e418af6fe5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `29efaed38864b405a88d9ed4d42a0ab65b8e3ec1854f9505e74f8bc160c81087`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `7174fe12a6a97837fd56688c13ee69f6be647f30c24c329a91fc7b11b153a3d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04f5f73541cf0897683e9ed54e43f319a36d42f53ff462edebeadff6f38833d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ef561803475316ddd20bdce0913df544d747637bb2a8e700f03086afcc38c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7d1ff5b6492401c54d92195e56c37caae72c60f876e845aa65b8f7ef76dc69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727c0ecfd5a3fdf2d6b81391535f039cbedb49e18094d657460e66967253d26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd746d3a668b43766645ee406fc10e82588ee63519f6ea26b74143336dba577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17875c83358029f5753cec58ed718faba010231ee61a549092909e708a1b488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f3db013f61af48fb0393001c1cfe27e5d00a3aa34daee79ebd6fc21ef8a293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2be8097293bc07b7c1c46f3c058cf2999ae1bfc0622757baf8fc1d28e324ba8a`.
