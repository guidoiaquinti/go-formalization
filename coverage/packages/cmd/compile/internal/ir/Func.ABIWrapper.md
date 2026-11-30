# Independent review of `cmd/compile/internal/ir.Func.ABIWrapper`

**Verdict: FAITHFUL**

The pinned getter reads bit 2 (word mask `0x0004`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `5d207e2aaef4e8b926fe6f4462d47a6ecd7f0b3390c6f6f38bcc08e61a7b6830`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `78dd94bbf49d08ab319fa8dac8a7241de44d71c5b1785d75b1178a0f9ba5c1c9`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `93e8ef9dd5e3cca95a88be578867f4febb53783f03cf495a812823b642bb5a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd51e72ed71ba556a3ab5c3fa0d7912169a87e20154d126aed263b80506eaf0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6031f02979a9a36efe9b7946817d84f0d935071ceb0d02e61019fa67f9d5bcde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de32e9c6b1cd0e67b8eeebb8068be0f68ad0a80958d834e206bc08ee7f8dd82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48eda35095f7754a3f971ef7d67cff50d5f8d7bf74fd6434c2113c1ab469fe10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9955ef6ae0d513e33681ea2c29f6c00126579e49e05983fbb322009561a92d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc00fa161fa71fac90bcacb886aeb7ca273e958655095e9434ec1526fff4efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79250f5a8d7228746a8c07ae523c56b2ab931ee705cd369d13b0fb71d5496761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5db3e6214138c2e3c6ab8a2cb5a3592cba29da35612adaa1b1cfcf99213854`.
