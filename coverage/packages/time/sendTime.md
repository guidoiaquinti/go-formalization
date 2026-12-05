# Independent review of `time.sendTime`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRuntime.lean) · [Comparison](../../../difftest/time/clock-runtime/check.go)

Evidence SHA-256: `fc5a969eb5cd01bd8a6625883476b99a73d669ea4b8caa507fb61f8d2b69e1f8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6a02061a47bb69e1109dd450e8d214ef4e0de79fa8fa81f7ace9c664e6be48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e27c4d9802d3d6f0f71aa6f4c9055eaecafd4ce8cfe9fbfe1ec3aada743c58a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4625da2a61cc1f12222f43cd8f7ac791f32997e7f21e4e4829c0ccec0ff454e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dddfed5efd0d7e71a052dd623aff9a2dfa7b70184f14def7e442ea91e4f9781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1921fa357c45b9568d709a50ea949c3c620474a31a686729aa5d22df630e78a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `375598f69c98ee2a98e81831c5ef56af3ea8e64bd88cf41da9abc28b4e68a57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035e28ed5652cdaf719a8cbc303af7b88cbbeece8feb6b1e5bc63a65f46d1ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d9424b56329c4eafe3423873bc518fd3d8a54e75638b6bc9366da192457681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0812ed3661d925914386416ce4178e7117d2e69ca5343ab760b5232cb17b9b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26deb0089ea59d2b27fcc7d4e4c5a788824c4d4b81d5b7febde440bb797d4187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5f629f8f9b8bf01564d7306e534dea8ad05be0b71cf074ce92706811f23e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc9acb3fde10d9ee6879f3bb61420f030d2e78c3b46730994e3e413e699169a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c563d14334cd9c23cfcf00837ab5fa3ccb76ecc7790e54504720b6e525494930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87faf2e28069298f2ef26b04fd94112bfc2b7a6fffa5863af1163b3dc98e92c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984da256bc5df98c79702cfdb0e48753327988358553ce7e3b9b05da0b8f923e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9df86873d3d3f5a9dd0a3032c0680e4cee4f8b6622634dfa9b47be86aba502`.

The callback completes for a full channel and preserves its buffered item. A nil channel produces no delivery. An available capacity-one channel receives the current time minus the callback delay, including a subtraction across the second boundary with the native Local identity intact.

I inspected Go 1.27.0's pinned `src/time/time.go` and `sleep.go` and replayed `go run ./difftest/time/clock-runtime` on darwin/arm64. Native Go and Lean agreed on 588 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/clock-runtime/review` checks five literal observations and rejects seven mutants across the batch. The native observations use serial fake-clock advances inside synctest, including nil, empty and prefilled channels. Platform clock sampling, asynchronous scheduling and runtime timer integration are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The source subtracts the timer delay before a nonblocking send. Independent empty, full and nil channel observations distinguish sending an unadjusted wall time and changing channel completion. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 588 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `057e4e9541a29d3c1a98df63f59e3b7f90ddc0da2dc72c59b22b7a206a376bd6`.
