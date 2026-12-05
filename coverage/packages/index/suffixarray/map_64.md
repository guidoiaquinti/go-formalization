# Independent review of `index/suffixarray.map_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the tail consists of the original positive LMS IDs through the inclusive midpoint, decreased by one, with all other visible and spare cells unchanged. Skipping the midpoint failed the general proof. The count argument is irrelevant.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned native exact private declaration via same-package overlay. Independent filter and tail-copy oracle observes all visible and spare cells. 27,308 boundaries and 60,000 cases at seeds 17, 2718 and 65537.

Finite feasible slices of signed 64-bit words with valid backing geometry, including empty/nil, spare capacity, and arbitrary ID contents. Scoped to sequential calls and the bounds panic class.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/MapLms.lean) · [Comparison](../../../../difftest/index/suffixarray/map-lms/check.go)

Evidence SHA-256: `d701d019a4e98c8243bb5e1931c41d4aad8e9bb7c136517504ab3dae03952f61`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2325260de9b4c5cd982b7872acd54a0b7ef934cceb6313bf31d570bd057f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763749739ed4a1fb9c0446fb9b04bc908f58954fa0654c7f8694657ba07cb6b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b7a409a2c6b8d00aee28ded876bb94ab99c3c6ff1c46bd382b96f17f50932df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `139e045a069fadee2773ba005afe7c8b0e742efee27100d57a7d2444c1843997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `256f5c81111fda752206f8ffe8dbb9b929b1c6a3ec6e72fa6e15c05c7559166e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399e9cb61c4537d0b4ddbd316da61d322f02055f6f1a5801adabd9aa37f24d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c653ccc1d7101188a1da110a557b123153b16da70fb6252634385b2a79f2f08a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe69862745d8d655b0d411cef2c3f753dc14b5f2853bac1ac653faa6266de2a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc1ae41c3793fd7e3182d659023189cb1e8c1a46f1dfd6ffb46eb15e3625a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8856780218e90055649a0dab54753559a80cc273e1407279bb5152951cd9920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe2220f33569e99d6ade38d55fb72bc6cfee9fd0706ca4d75829d33bf01e722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6112d454970ec68876c0478b6d44bf04b20a93e96f0d14038afef3a2069a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9150fceb7a52a3d4daa4f2facf1642d804a5f19fc3b331b4350ec12c987847c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d2a3735885b0a9e1c93f64a5046ebd181ffe608d6c26f091e2f65a9707326ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e03ac09416098ac51d205d0a29d0f0d877c1f0ade5f089c9b903fc650f2e184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4dec369d0b6f56301ceb0d25d8e5daf04599573b793e7a968c559d89562767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f9df374463c4ba689c7b5bb5fa3026d8e5a88df84df012c45a3b803643e280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c4eb494c94d707c1067148591f7d5f0d023731c5da75cdb7f726101460a700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828005fd16657491bfe628734f16d9be6f1c6323f6e555e73a3419d432cee4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364a97b0a5a249944ec84516897d8f86c54136ccd6cf5f0082fc4bc7be45c866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18754abeae5034e0d226c39d49e7db959ff63c6e7e203cea6dfe1dac7223eea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29450b7cf4f941c95f5cdd3d01296a6613331537c5cf289a2c803cbac1b4f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd9d8e966b1b1eb9d74d3023c2dd18cc7fe4331e1c5471b1b8381d8e077c863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb151cd8fd2846ff31d7d7f5db873ec7b2b79334fd92a31e21e003362096c85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8246cf2c17aa8fe73d97e49d3e013d35987acc1de8eca91676874e073f93ecc9`.

Go 1.27.0 scans the inclusive midpoint and earlier cells, keeping positive signed 64-bit IDs and writing each minus one at the visible end. The original order is preserved in the compacted tail. The count argument does not affect the trace, and an empty visible slice panics before writing even with spare capacity. The full replay agreed on 87,308 inputs per declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Index/Suffixarray/MapLms.lean) · [Comparison](../../../difftest/index/suffixarray/map-lms/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/map-lms/review` passed six paired native and Lean fixtures and rejected six changed observations. The controls distinguish signed 32-bit truncation from 64-bit positivity, inclusion of the midpoint, singleton mutation, stable tail placement, an unused count, and the empty bounds fault. The scope covers valid backing geometry and sequential access. [Reviewer control](../../../difftest/index/suffixarray/map-lms/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reads the midpoint inclusively, filters positive signed 64-bit IDs and decrements each retained value. The count parameter is unused, and an empty visible slice faults before writing. Six independent rows detected changed outcomes for midpoint, count and backing preservation. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 27,308 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `19761a2a79e5a1bd4ea37a8f01eabff405509990e774f291bb867ad930efd9d1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
