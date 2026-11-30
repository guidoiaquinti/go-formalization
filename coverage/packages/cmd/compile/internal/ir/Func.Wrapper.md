# Independent review of `cmd/compile/internal/ir.Func.Wrapper`

**Verdict: FAITHFUL**

The pinned getter reads bit 1 (word mask `0x0002`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `c30ee7a528f27cc28ce3bf0da18d9a42dbf530e35c12cbee5ce71cfdcacc5e6f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e84c5525cabf0d8e6b594db72214198946ca7c96d0b8929b669a7e4c8f982b5a`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `80f8cf0a56aeb604534b550cce358acf8be74318a53c27f8d0c1974d1f68f74c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4891e102244a2f1e4160b615d37d807000a0fbd7b1ed9d1e7843742ac87737c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532975067f6710c674a4e76432443980cf4adb3e00835f0a98f2a8b16a5b5c95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490fb03d560b03bf49830d9eb79a6680a1d8a77c7084cf83dca8c2a0308400fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a350627692ccd9ae7e5da92fa0cc5e173f6d49810652881eccc830e3335e772f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b400ceb93b27762b09f6477dab73d7c71111d27ea8eb137c94e807d92b140c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7afee6c502aaf95eb7528ae846de88b59e069b91d68356a8aa1b5cef2bbfc0aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d468575b65ac24036b115fb7daa23f0e7fcef0e5fb3820d5c9c34c6bb71db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0501f8cc4e5b8c174d24d5332a8a9cf425d20db63f931e422b6d0a62a6e2381`.
