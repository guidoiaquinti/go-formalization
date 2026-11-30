# Independent review of `cmd/compile/internal/ir.miniExpr.SetInit`

**Verdict: FAITHFUL**

Setting preserves the new header exactly, even when old and new headers have equal lengths and capacities with different backings. Leaving the old header in place changes all five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `b857efb5b763fcc616e8104c0cafba69cd6e6da55a23f4ed5f51d3a80b8de884`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d9a8a56a486187dd063884a9827bb70b0f7ef5df5b106197fec2fdd5f47eb08b`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `863536d434e3dcb4d82155edb49119ea21be531fc454fb6299236d778de5942d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93dfab6a19087c8ebda50d6bb238e8ca61424118c01150742adc932ac688f803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ac29e655a1cff7696c5e08f001e24ed95570f060c173eda0c25968e133846f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ace3b81231f96611825ef4550e8e20b8e5f67b8ae27156f71f0db6e056550be3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569ed15c11e2449214dab6fb9f64aebba0233a19cb9fe6b86eddfaa77ca20377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `286b064cbb4d6434feb2394319c892d3a2c214acded5ba12bb778b4aca13737e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65419a4c8e3ffdd715d8ea524f3deb7cd22a58f2b04c578728141b893d77f079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f6746caf05fd54509282666b603e96434ace3a344100b77a95ab8ad5db3bd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae84ff5c6b6c00ad9e81e094c115db1efbddf64f05b997b67858ba23df81e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ec401197dee7f628bcb0195060197c75e1658c56159da3d281621a8cdb2c5e`.
