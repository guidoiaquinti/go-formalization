# Independent review of `cmd/compile/internal/ir.Func.IsPackageInit`

**Verdict: FAITHFUL**

The pinned getter reads bit 10 (word mask `0x0400`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `3fd1c1cfcb26f0fee6a1f5fe47f96f113da0272e2208896f7c49b9c3c9aeb5da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f49447b0e234e636385aec2a61dd900a2d8c8088196bf78a934dcbf2f5bfb3e6`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `725ff7848d8522fcd20bb4c897a711a708a3c1e079bc61665487b832569e1665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a560cd0b277d6b717bcc8755c2dc927ecc3925664196d8f1c6154451cc94a61b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b268e288b0e26357549f00d424e7ceecbc7a6612825fe859dac74922092f4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b1cfeab37baaa02e1ebee7a7d2011f3ca0380beed7b0fc18d4af4d8207c3b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226c45ac43b96e1148626ac20879fffba67a6e66704f7361cbaefd506200a298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c495c255efbc13ec658fd5ca6883ee62025c8eb257d18d1ed5cd31d05c031f50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4755fea7cb7ce3a7996178583f3831dedb0f7307199fcfee89ed1dbc60f22d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47879cea81ce39cbbfd9c3c6e78fdfe1a7d7f7a3193d07b4d2b983c68a4c89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d787e84127b8c8637d7789318a97e0faac3fa167a3edecb8c2600d2f38e9ec58`.
