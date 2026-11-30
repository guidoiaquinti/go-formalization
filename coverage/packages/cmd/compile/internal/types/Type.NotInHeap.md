# Independent review of `cmd/compile/internal/types.Type.NotInHeap`

**Verdict: FAITHFUL**

The getter reads bit 0 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `906798bb8c758bfaf8509710d56a1b0adf5d5752a92d5f55fb21fb7af5bc4ee4`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `9dda13e95f62f21c8aa0a03cf8c5630c7626d154f2e55ae102d3e2452ecde3db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771664e1552c3053d6d305885d58f58711d1572ec7c5c1b190229f210125b85a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da0fb79b35b38224e7b6361f61e956a0972c134524c2f9978840f2c7f38052ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46581a873932e3302e4bae2661e45b68c10e14bd4e5be07468e99dfe25189b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdf57b44fd0300e0d44b0edb0865ae3ddc9312c46f7cf1664016168bd7bf5e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d3a2a1a71f007926c38acf588f9634f1cc33d21d422ff0904c0a6d3051c846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d34ecf2121e981c4045a3dab3108c5b30e0b581010f4234058f22e0dcfe511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78d6d770b0e82956de235720820abcac2d0b2d8c13be3818ba8980d7f54f2396`.
