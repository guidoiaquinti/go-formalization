# Independent review of `cmd/compile/internal/ir.Func.ClosureResultsLost`

**Verdict: FAITHFUL**

The pinned getter reads bit 9 (word mask `0x0200`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `eb90828211ce56976cb58b8d0189740cac707168ab6802d27a59d05723b1c3a4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df4543224d49ee3c9f0a9bb2bf1c9976577d278b13b9764940018c4e2d34560a`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `924b2f84aadb84176e8712d72592538dd16baab808dffb0ccaf3201dacfecc6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc4a14e375095e7eac6b1eabee95ec968d2e8e0e045101e3817c5ef791d0b847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe522fbb3445fd53c8738da548d8681960ecfcab55dba3a7521832f108d7863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f9921fa084776660892f880e09a39db7f8da1e5d2288f9e995521b6a425294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30f567183c0efc40621c0baa921fd9c4097d8d10df4defad2996a7989fc98206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `913d776a2145f80757f888b535831167d0ab223b04fb71e0b15d89f898aa3a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371f23968ec1cfe33870f74c40a644574fc173cd0f2bfd8ecc264014f75d6806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d861b3b63c279a67963e48b06ca1e2eb97d58732bf85955af997de115c3be70d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f094de3126da783fef8482aaa760cc83b0a42954dff622735715ce00f1cf4d`.
