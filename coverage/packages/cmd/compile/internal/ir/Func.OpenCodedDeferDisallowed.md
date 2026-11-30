# Independent review of `cmd/compile/internal/ir.Func.OpenCodedDeferDisallowed`

**Verdict: FAITHFUL**

The pinned getter reads bit 8 (word mask `0x0100`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `1c672cb90a45a3aa3208a76a0b011ffea7ab53df8af8e30436614c34b3605bb1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f11cdd03575014585ea90b5434f8fff45d334d8c068648684328400cc33dff2`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `eb971495464efbe098c185c73be658bae38a313611d2661efadaf216186def59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `190b813317e2136e9af3c27c9007f9ad4c4018e5e85b44a28018110da1fc0122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f82665b34bc451c32deb6f02fad94181adcc829ec7c7f14685ae3fbc5ea5889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f8e6f117b77fcddb4b4a23323a54ebd423114e148019eb715d270272ca6514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3e489b6930ac79004007bbe0d1e655de277c3579a44f20926b7339c39905e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eebff79a83ce8309cc8eb088425261f80148d6e0d1c4b2fe70a7235192a4006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20d61818cccc76fed73adcf21c0dc8df3ec5b1fe4e3ed799314cff0a2e732149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `373c8e979175df8491a4ad741ac85569a8b4469109311fa0447a022ded5de12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a2f9f6c7ba71db552e0dff66358505f28f820d935b79e5ea6a50c8f7a28123`.
