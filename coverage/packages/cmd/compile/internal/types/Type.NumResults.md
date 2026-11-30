# Independent review of `cmd/compile/internal/types.Type.NumResults`

**Verdict: FAITHFUL**

Result count excludes receiver and parameters. Returning total field count changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `5c5d3c602cac2b84807c4438bda82777ef40c1b391552c029842490b0d53ae46`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `3fd34d2f32210b222a85dadd561307aacd5cd63b77ff6fb7b4fbf6d446c4ef16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `859b304eb8906b2acc6e3c4adc46e79de3e515aef101226865e2f363c1c341a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d004b762fdc0c9d19eba79c1ce2f598c80bfce43375d5f145a0a0f1ea22c62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c90aa355de4890bcc6ef358673ff7cb92c0981072bfe26bf2c0c754f7a5d891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac83939f75c3914dab29d5c6bf2d43cbc314e5cfb916cae7d877c70a32b89371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `178c2a14be8048af942d68a23e516a1a8bd36c39bd4320dc8f63e40f23247ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf205b11710e37ddb08e25d437bc7869944fe5ba5f58ddc3356bce0518e33e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a569813f65dc5db8408bda85aa9b6f1c37e0388a0e9d70346a5e7e4f93197c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8fa4867af8f3929ed702acba5141c2bb20fc022fe43e3e86c9db198c24dd76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e78d56d649a11857892d6b1c315667ab9e239cf0c27e21980734254ecd637f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73c9c7742e730881bbfd69a2996240c9e35791dd3a70e02f2ad5d357b363723`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a1555f09a5fb42745ba6dff96724a2c93a3d9ca173946efcea73cae583be608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4574aa6819ca5f9a1ae0ee1892b3dd666887fd13b9640d2220afa4065e967cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f92e40c9c73c12fbdaabce76bb4a4acf6c2e2e4707bed1d28a48b65b8430cd1`.
