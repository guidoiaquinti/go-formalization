# Independent review of `cmd/compile/internal/ir.Func.Dupok`

**Verdict: FAITHFUL**

The pinned getter reads bit 0 (word mask `0x0001`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `9bdadf147830a77ea7ec3f597fe2d57e30e7e4b31d76db3f1c932b24d6781237`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0ded1604a94bb560b1b597702c2b6d46a2fd5d6686ba0797002b5cf72702b37`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `366db9ec5ad79cce4056eaab33f1458554b7ed59ec86c5fa87524b001bed5177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25909d86868f1735017af500410c871a89bb5a4469e9983022707b67ae60b62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed51ce491d6cc522a38298749ed457297ba3fe2311fde80861e63c1d100f5542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af076eb9e4221458ff1ce67ee2b2022f0f8e0ce201c21b936a5ece268c0c3941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27178b7f85b4b90699189b9c6f87a3c3c939171f2666ba329f863742c670a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ab774108ba2c58de4f98cb4e8f693fcfefcaa0d64bf940b4ebd0a841c4a4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab737fc2324d0a8b778084a4b6ea9998f7d70194d861c6e3bc4818fa17b9778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6dfec39cb90a0e19b676285fb4273c71c97af991044a1984d632f8572015f26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0521bc4221fe66a44b444a7652d463df8469a8381c0263a7f3a24a462064b542`.
