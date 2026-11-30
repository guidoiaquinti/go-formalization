# Independent review of `cmd/compile/internal/ir.Func.HasDefer`

**Verdict: FAITHFUL**

The pinned getter reads bit 4 (word mask `0x0010`) and preserves the flag word. The independent fixtures include each used one-bit word, an unused-only word, zero, and all bits set. Reading the next bit instead changes two fixtures for this getter.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed exhaustive checks on all 65,536 words per accessor and thirteen independent literal fixtures. The scoped Lean kernel audit passed for all ten registered properties. The restored executable passed after the neighboring-bit control.

Scope is read-only metadata on a nonnil in-memory function receiver. Interpretation of flag meanings and compiler passes are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/func-flags/review
```
Evidence SHA-256: `66c9eead8e74143cdf3b2dbde55fe339638f2db16343a3e9c820b98dd362b2b9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f3050bf37349abcd1d225f0b97a9da2d64111e8ac118869ca205fabccca0e54`.

I independently replayed all 65,536 flag words in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `e4551c26c25aec6aaf599e786ba535867064272e82f90b0346877c538f48c3a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `570ac88f88edf34dc5f69cf0370a86e68944f4db511e9aa609e14c83b4350042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0038dfd1ddd31bea50452e040d07a4492c46790a4e1f5f9308b1c0d2bd0ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d936c8e7b34488fb61533fc122b8ce214f9f875281a3c11520aa81e81f2d086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac94b9fdd833956c2a00e36ffdd5ce84434c117d3905fa0d363f5c2f18dabd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad0fa5813eec7d31b97b9cc029af80bd3f76a6522d495a587cca3ac8191bb2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57cb6b220a24fa8aadd688d61afe2842dcc29f42cb6f495234dc7a552240df0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef107e5f60db9b25e06fc9f2140178d8cd1982522bc59e8d110d4bfc44943b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c14b1ebd6607b704564283dc167defdca96110e6a08ea88332a3ce5284d29c9`.
