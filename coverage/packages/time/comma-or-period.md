# Independent review of `time.commaOrPeriod`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Recognizes only comma and period.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected recognizing period alone in 2 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `1050299937f43544785f30047f0611512d085c6889ca7cb00d3d6d56cbc2fd5e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2631d76963f69dc565cd711e430585f452f8bb701fe154efa3977ddea6246ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb7800970ba7780e104235d8f890de241483b672735c27f4e615ef42d4fc1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a808e294763e4e57792d0ddae2dd5ec75a6e9c332daa8e90fadd0bb7f5edd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa35ae906f36c728948b77e8fe72cb8b6174eff021950601c0aa7e6af683147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6251cea394d4073c0b2f34f6d392d0b61e91cc3a1dd6d8243aad6b98f736b495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b38f1eba081941f94e7566455731b86d987a7ec212646087b72ca7aff40b40c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e1fa576e291af86934fb23ec93b05c64c47cf1da1c550b81d45f536bbc9d76b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9226a473af2312922da5af5dec0f2edcd5cd3fee9fa2d09468567c43cddb0ad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610ca6390220ce3046c181e615bb0d2878b8d1af7f40e19dc2c5f512b1db787e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46121bf09312d815eb4f5468e05c5d0c41f9665492bdfcdcd602a2a92fe99314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac71df569f12963e65ce7aa8806d93b366d040df6d1a37551a58c04124f25e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f2de20d37bc8c12d6f0539d24b4c1ab4fe82d795610051f47e2df9d2264f0e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d18febc2dcce388d24b83c7d61ebe895ea0f797ca43e789f09947b8dff8018b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35dbfb7bc20641cd3f59830cbaf73644122f72ff893f6e26cabf512df0f8c88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01bdf1e523e4afa9fdc818871215497bb7b3f1367b50dd9ab35e3ca98e01fcac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43856c5783505ddc17feed8dba6ede12ef9eaf026196022b6e7e0fc5c424015d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e32a0a46894acf9067eb9a570770818f1b4effb8a4ff5d6a3915cee00a65f9a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2cd0ba3b2828e3b302316e689c223c6d40047323b36f07dbe48380345c01fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04e0e82bcfab1d0465b870993d071f2d22853d46e2660af26a558e46e3f5c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a112cae0f8b3c534d1b5e78d0e27e9fe5c811781092199bd7c359d0c793f909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726f2d49084f98ac438f3298108a620a41b93ca33231073ff4830627d165e9db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da269200a03c230c8eada5a4a55e95e47a3c285fb0c75ae602678e4c69380e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705d9bf525f2b896233dcec6a2874ccec3dbac8aed17ba061e09451b1078294c`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper accepts exactly comma and period. A period-only mutant failed two controls. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `eef56d2620d63ec6af16eb37319d2af0a32f6e42e8bc657a2ce499cfb784369f`.
