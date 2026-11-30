# Independent review of `cmd/compile/internal/types.Type.Deferwidth`

**Verdict: FAITHFUL**

The getter reads bit 2 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `40b09f29901f184e13fe16fdbfb7d0586adca54633cd6172b802b335ad22a93b`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `6b2b69b6af74b4f944b2e62b168e1921f6d6b71a630692d94e41b4f0dad2ad35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb8ca928bd83905148d41c9cb51654a6b573b9dafbc6e76c58b9be66281675d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4d4cf27f592b223b6e1039e26c84213ef83425732a143f8003cd8c62c2b5e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f24c8d9457085c3568461cd6855c48d33ecca1863c9cb87a5c299184f5ec6e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4451ff4a24cd64dc2b970b856434d232f18ed9bca66557eb95fe8bfd2704625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c03086cde980fc49d7302492c905b1f507184f0bc65c95ec718d4a721d17e531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f5468b68e71159ee552f34fe5fcd36de4b02299eb2a4a8834ee904d195e4e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1c6f395c26af7e7f7750e7ad8889fde4aabb8a1b958777cbc273a0bfa71a31c`.
