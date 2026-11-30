# Independent review of `cmd/compile/internal/ir.miniStmt.Init`

**Verdict: FAITHFUL**

Reading preserves the original header, including nil, nonnil empty, and a zero-length view with capacity. Always reading a nil header changes four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `85961b66eb3a6646b10e58b5aa236beba4c0fa5614464043dfe2d36d7ad03a50`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7f11f323a071a60c9fdd6a14e8d50df69b22ecd2f5fb39774ebfcb1311a30639`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `116245ef1c3ce4e976aa4e9ef08b5015be20c073594e0e6599bc85b5379e5f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d18e220f798231bdf0b7fcc0f303ce7cd3d0589336a8fdbc42927ac17236728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e029fa6282ee97cd5a4d37d1d9cf895b4f5e6484b7a3d06d8e6661f7bcc5b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e2279d82756eee486979f130e8ecafc583f09a3c19ea027ee581122901c92ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d963b3fc73f78ce539636c53b5baf7d39f8ad3305b53ac1661c3f3af1da52d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baf3753276283b5dadf63630db0db0b237c85a157ae5fd6c2d460cbef1aa4ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f06ec75d30687f08e38e72b76d403a20c79dc456d5753ece8465112e619ee0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576c5a2ffe564f281dbf851eb24e75c8fcb2ef7d8a6ac34e54b853aacda56c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b83d90e550d17b7c072269303c6071db9846d8eec93a8918db6d23dbefbfab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecad791118999060dd1e595ec482aba0086ca7abfd59ecfeb405f0ccb81e702c`.
