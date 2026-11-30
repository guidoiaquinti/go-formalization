# Independent review of `cmd/compile/internal/ir.miniExpr.Init`

**Verdict: FAITHFUL**

Reading preserves the original header, including nil, nonnil empty, and a zero-length view with capacity. Always reading a nil header changes four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `7c1d605c0601472d4d58bd27f2be842a14230ff8132ec4ca540c7441e6af313c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc35d32fac4f4614e64381907d9c63f7cec0c1eb07d304adffdfa09bb26cae92`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `5a47676bfb98b72f2d71104cad979f949069aeb3ae1f3345b57b493d18191425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ebf48eb790f88d820c5e64f0d7e516d8328565f32b4b395edeacad81cc3d28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aebae22f608c4e6a04feea781d4cb8d2e6652eeb7df318541f454ad39acddaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363e4c91a1cd4257c2b071fb8ab5c1c6036e56b755ae849fee3822d4c746a045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cd134ed96f5ba29831d469d0a2245c01d28d27c30087fd482f812c4b586edd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1818eb8d1d5ee960f3473605e262389e2fdb901c1c2c8595e385278f63a6634e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `549d9a9692b48bf635c5124078270213bea2596fdfbce4df7e0e434fdd1d20ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49d5e62eb83a797231661119829f58fef54e1dc75a6e0ff9ea754f833b2f4d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0c5c485092867d1eb154be1ba9edbe43aa282574f4e09bb4c32e748ab7945b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838333250feae120bcee5bee1be9b6dbaa21b37a02096d9f4a8e5cbc7bbcf76d`.
