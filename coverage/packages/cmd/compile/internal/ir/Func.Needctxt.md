# Independent review of `cmd/compile/internal/ir.Func.Needctxt`

**Verdict: FAITHFUL**

The pinned getter reads bit 3 (word mask `0x0008`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `6e9b7e8543f5c3e12c373875b63fe01d510caa276ad223432fd2e55ea4bc7594`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `312535fcb7a914cc28d4836cf8bdbf6c44758291946234daec3ac7e3006e6624`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `3bf12ee3bcc798d5322f15d87e5e9affd2ecd0d7c69b70e2fd6aa70a52888304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca63e62a1eaf066babd4fb7b2938b328521c992456bc5cc909f8fa6aa1c3ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e15ac646c57232be79e49a42c6b1ce584e5fe9e63afbbce4ecfd041f9cebbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e21940c0ceaf749040b400a5d30c8409ab39aa6dfc3036e180189f21993f893b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c21c638361c9febb9e013c46a34d1bf99ed93c8c052df4cbf95ae7ffd1c35fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd0c4cbd3d3e34d43d2624afffadfb409ddc9ccae3e5d86f074032839a09cb78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9277c12c8a873c047033fdabe158a4307acc25481c633aab59ae1c3effc2e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e748882ccb33563fbbbfd5cfa640fd4635eb86a27425f2ca0d74aaa84b7a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab3bf955847d71c88b9a3c71ba850e239a8f901895a3e463f7215557ec5c38a`.
