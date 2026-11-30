# Independent review of `cmd/compile/internal/ir.Func.NeverReturns`

**Verdict: FAITHFUL**

The pinned getter reads bit 7 (word mask `0x0080`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `c37ebd3bc85d49b820ffa5c23390e43863baaa359d5e5525a318730203f09cfb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c5ee4cc4adf408006164a2a5c0c4088bf7f7fb326825d4a7eead23e83dd2b1b6`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `04bc7872989880ab6bd16191c3428566e98c82a3b2ef047156de2dcd6aac2671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aebb165a384033ef2971433d71e865ca3ecdc281375dfdd1af52d53f46e280b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f94785ad722990fbff81d477527a89e187888ffe159f06bf5ea0e407714740b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ab47d5841c5e00239d8889debe52f9ded065bff2e97a535b135963173a371d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e55c9399c3533ee41a38883d3788f98e50158192219c93e2080a93926865b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c1a7373f02e7b0895d65f86629d54880dc587c553303242739e10cdef0cd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4c9bf0ac9c217ff7ee149b5cf085ff396027dd000fd88a6d12735e59f4d6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d966d21fb832e7f2a7ae59017817c3cc3f57f1e7cd44cb9468e4723f82dd66a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ea9426e40bab8043eb86c8d45bc1506e0b88c097b56bd44e96e39d0e77ac1b`.
