# Independent review of `time.digitsLen`

**Verdict: FAITHFUL**

Reviewed author commit `734e225` against Go 1.27.0 `src/time/format.go`. Extracts only bits 16 through 27, including for a negative native format word. The control detects failing to mask the shifted value on one row.

Pinned Go and Lean matched 7,920 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed and six mutations were rejected. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fraction-components/review` after building `godiff-time-fraction-components`.

Native format words use machine width. Fraction scale is compared by its raw binary64 bits. Generic fraction parser scope includes raw byte slices with capacity equal to length, with native sentinel identity and no bounds-panic payload comparison.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FractionComponents.lean) · [Comparison](../../../difftest/time/fraction-components/check.go)

Evidence SHA-256: `e923fd347499b6ee339e56abf9e57fa412f554a8b45e4b9b5663d8e80cdcc49b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59e68456a581bf03347e1a43b4026bb9aa26dce7959b721716678c811d2493a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6c988aa09c7aea1d6ad72c00ece6dc543b78e85c1f29b0afd411f4f14c3a6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88eab878221c4603662c05db83366c4e36ee551e876151d3f779774f50eb4bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b7c65858c9c43d95c5c5da6d291487a50c6f513b0b7043a4162420b9b9e77e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09bc4e78e3643a9b39f77c8b81f4c9e9acce8025c31c72211928c48b5bc14607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25dc8fa434fee39ac225473b8476db04c97ccd034572be63cf6866def3a04d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8334744707e956eef50f41b210083dccb0828e501365cc3c0a192681d8b1af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d532ac4dbced1b1526820bc8b7aa4f7e009a1eef3337bf88d6bf3f040e38b580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9f5201f0f214d31f1264ae114afbc6180718075108587ca07e96e2f8d720cb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411f0abeded7a8bdd7c178757965b3bfbcefebdf62e82401e392f2f202fbf2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac2c134479def115971467e470d34313257792ec4f8adcc44fd0d4d711044a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `271b98a29174d934b58c0d6b4c0f24e2fb0599de144cb73c9515291e329c04d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f1304e5a41bbdd0101a5cf38e5610283290803a13e8072812acb6f433cacb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8863576f2ba9d4cd00678c10dcd5038724e53c1a4bbf0bb997c8a087427c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ea6f351654344a5a159a150252b97977183e86f3508886f1a146cc89d026cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64061bf5b98c9591ca0b1e9afa6cc64554749f6df125307792eaee55f42cd191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68a701589154d5ed234296af973d8da1d508f7ae72d2870a02291bbc94df7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080b579f2ed7cb0372e70e3bf5c033c822ff66f6c7ac1b45ef5050d23008d2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa67d4da8041690104fdf32620c2f52b2309aea20f1a8820d37c42c5b9b5f5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1286621974c1a8813330c35aed2d3a4e4499522ee4d45c3c614e7a3b2775846c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be488d715c2ee21ed8c52a0fa0a86a8f0c816547d176b33f1c6825f671d2d12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c17b2c68a7ec5b3a28ee7548151c25a53569451b41a2a40bff88027d0398488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6f6612a8ccecfc5e764ac7d86d9a77db5c8a056ee8281798b7d22616611232b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The extracted precision is masked to 12 bits after shifting. Returning all higher bits failed a control. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 7,920 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0184de74ebc3a12a6420f761ddb53796197360b6b310ebba3cf8c6c2daa23291`.
