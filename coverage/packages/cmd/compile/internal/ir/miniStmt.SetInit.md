# Independent review of `cmd/compile/internal/ir.miniStmt.SetInit`

**Verdict: FAITHFUL**

Setting preserves the new header exactly, even when old and new headers have equal lengths and capacities with different backings. Leaving the old header in place changes all five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `7a41ff24578283b110a9cc6800c098ab5c34f4e03d9c8e4a00465e5d750e92ee`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0833d797257ae72d008752837aa8d79b3937713bf0d870a68c75fc6a3fb4b275`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `000461ec96f19b9bac3f49f3c38c7fe2c7cbaef176109782b1205aa81b0858be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95316a21234c4e5010540fcff18207aaaa0c4523b00e49810c95bde04a242cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be396c72de11a41d4d3ef79851f46b253241c87d62447987f0ebb68a775cbf27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b28d7162465e44b12bbe3307af6b8ede773ad04f567abec158515bd9ea9d394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6d08dd9419f6323801955de7757792ebf6c2a0bece5e906b29b3de4bc153eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f8e2732123d37172b7cd2032a62d27ec22a3f6b3f7c40b6d37235bfc4f84356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa803d0a6f09bd03c0a8d74a31870fec9dd5aefea120f3f24fb6e55615ec853a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b609f5567b617b69c724ff71ce2dbec2ceb12583a4e7a89aeed75e2432f624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16af5ae50f1eb3edc8dfcf48b3d3ed095d690de8d46ba272b252fc79bb21ddc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9a3da4020d74c9508bd1801fc5a1b47504966e0251ff6fad068125173a738f8`.
