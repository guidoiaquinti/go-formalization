# Independent review of `cmd/compile/internal/types.Type.Params`

**Verdict: FAITHFUL**

The parameter slice starts after the optional receiver and retains capacity for results. Clipping to the parameter count changes two results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `e68248741a67f1d629d60a19a9ad2a636e2e829fe0f322ac00679300adbec1cd`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `4127af9913e4024ef2f27020103a0f2b081b382470a8c212415ec5af2f52a743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446e5277c0f7c2a06ef4ecda7b174fae74d34472303f1eb385d3761b3e7d2938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628af6634ed43d3271ae0e5f5955c52e0abfba6d3ef295e136af3a9506594e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862ab9ab125ad23a1296666a1d74b317101d190271056f43712a178e97664d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e06e5f5ca5ea1e78df02c979d628198568b09625b3cde9e65374eba067629962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24af320247f4959687b82a52c8b7c5d2a96a6f59b0f161498d32244e95e576b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb1f3e8281327f4d48788f44813560088a3e8cf572888d95307cf2d14761ea38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6e2f4d5300ca522c1ccda5b22bab1c3c31505bd4ca6d53d8b9521fe0082502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04fa5269965c7ace18d7a6e556619c47b5f39dc162b20a0cb7d03b3d5bcd5d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc72a87f98108ea86c8849735a8fad0d46703842a60a4d3bf475f789f9c8211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0bf6528b20fd5b856e90e1e417558c7c125d04594727fb11dd10965a5a1ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e77db6ac8f43dbf1eed5412250ebebe04fedbfc26ce3fd1a1f13fae5418ce3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0632cdfccba36f292c7b3046b160d6a1738958600a57eee00f425c77635583bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8b8487f32c59d6306ab0c6b31b1b8582d963b68b55a41a9fb3c67d99a6d17d`.
