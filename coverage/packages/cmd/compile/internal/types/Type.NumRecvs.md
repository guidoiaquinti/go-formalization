# Independent review of `cmd/compile/internal/types.Type.NumRecvs`

**Verdict: FAITHFUL**

Receiver count is independent of regular parameters. Returning the parameter count changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `01293914bf8757afa4e777208889c0e0042f55ecf82477642597d9cec266c10d`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `0139cec6fbcd5e6c36eea60a57fe15499a3d6ce3e3dc20ec0e5055c1176252ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54612583009b58f7468c5a8bfbfc32dfebbd2849296915e589b058c9d0319e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe9395fa35f2b54be4680b30c9c4f9961a433a9b8edd8426bb6a33b9f5d1ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5efe4b19a4058339a728e7cc15d3658bee7b25423bae5f5396b831d83585f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c5466fa856ebf21c32a153bc48cb72df90797d0f16982606a5c2ede9ac0dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd7d6e4b5ebcd2335c2631f3c0c3c5ffbdd9a90126a1c1a5535c4984ad2021d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea0ad322b3bdb094c6109c1cfccb3c37192f3f3ea78c45fa627d2dfd7cd8ec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24eaab497c291d014e67a9d0f4b6c2f4dd0f8508b91df97c71dc7cc6f191bb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f790a72c982680dd9cfd89651eecc905f4e0257237a10ffd9b6ea66aa3352fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c947717124673759cbb4bb9f71b7e61a0dd6b3693534b0657e62f88ed9812e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae96900c4b705be3f2d2300eb7918e549b2f15c7f362a67c4cb10520b0ee9252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dae0f2a3f21fdc8fe582ecfbc6ed272924f64bb5bdc2a520d8bb4272d590e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b7f8540665d8860cef20bb1ace69ec243490c248e97666f43916ac9c91895c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a08929a5bb3918e51a9044baae4ce9f6a01d128c948b6342f2bea2ba82efbf0`.
