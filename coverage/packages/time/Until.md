# Independent review of `time.Until`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRuntime.lean) · [Comparison](../../../difftest/time/clock-runtime/check.go)

Evidence SHA-256: `5691216066283b01404488ac9d56b2e1f96c6bc66797e729a7c8b7581490ae9c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0cc01497d5b571d13b7f1791ef34e02b19703635cd33b7683f56e9af5b2b4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65c84e504c7d0f7853e5720337f19f417f2ca97df6f7b76f43346e129f2a394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37426af154f81f383dfcd4153d6b39b58ed84cf0d05145e3bb6596f4c49de1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893660f4c12ecef30d144e15bcda0cff53383ee92e7aaeb543023271fbee59b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e870941e80f3709503c267a36e03f33b5d7411bebbb5f4fd43025795c4b81cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b10ca18dc5aa4bfb5c2ba432e5bc948b0fd2d485a3597693104f6411300db66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2a18b9e5f6ec5c532c6a4576c1a43333da367a53cb833b333a7729efb1a01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6243c9a0ba42f0c770f2b8e26839075b7756ca8aeb78a2e8a18dd3bf62272078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad0cf7084875c5a43cfc833ab1eac7b39e0c231a6663044c735fc2766ae5a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66df2c0b4829b56e1b109b70d06bb5c6c2f1f350620d6b46903f60cc10672cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1490027343d65ebaa57ecaf286e609f08d66561dc1c45bf85e78ba4c03796d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ec7d2672553a9f2719a1278a4c9280821ad01e8aad0c976bd5bb7437a86065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8618353098a58222a7baff157ea146f72359060598418c090d3ff0592ea46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1467e8926a646ee99b278adf7065dce880c1b754e3ea77fdbbc14d7d2c36a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca55f99b3a9285d89d64723100e74ffec63f25e26b27bdff2735f2c654f455f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710cb733fa823beb6b7aeff43f638a65c8c9d9116371740e28e2377c905b9600`.

The bubble takes target.Sub(Now()). The independent controls check operand direction, both duration saturation endpoints, and a packed target whose monotonic reading differs from its wall interval. The live monotonic shortcut was inspected at source level.

I inspected Go 1.27.0's pinned `src/time/time.go` and `sleep.go` and replayed `go run ./difftest/time/clock-runtime` on darwin/arm64. Native Go and Lean agreed on 588 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/clock-runtime/review` checks five literal observations and rejects seven mutants across the batch. The native observations use serial fake-clock advances inside synctest, including nil, empty and prefilled channels. Platform clock sampling, asynchronous scheduling and runtime timer integration are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Inside a bubble the source computes target minus Now. The control distinguishes the opposite result and exact saturation at the native bounds. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 588 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `225652a59011e43d20614744ad56a2ff16a2b38d93d8c9df99d7952f613e1193`.
