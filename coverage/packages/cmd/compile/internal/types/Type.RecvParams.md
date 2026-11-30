# Independent review of `cmd/compile/internal/types.Type.RecvParams`

**Verdict: FAITHFUL**

The prefix includes the receiver and parameters, retains capacity for the results and excludes their entries. Returning only the receivers changes two results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `41640834c4245a47a42f69a468101369b6982f7b47748689197b12bbb0aef8d5`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `6d90da7f4c6681b3d7923380a0390c9658c0545afea457f245df531e887aece0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68aa5ab44eb63298c37b660e78c882bbda6adb88776b523a705641421a66da84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d238856943f1daaba8e4daa2c1d5091b72ce6b6f242f9dd3c28517f1e09d5229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f4eaa34b115bcad111d40713084b63c466cc75cc27fd490dcd47d194bdf7a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f9106916db77717ba37b9f0cfde72a69de488c77f5a0610758d56ba520254ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1abb1bb07362ed8a8af7ada24db6dab86948819aacb22ddcf1fb40fad8fe1798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd76de915da9f115762425f0ad94b00141883e6a7d8b81e72fab360723327107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001eef6fd725171a2051df88423f21d8671dc3fcabb44cc6f7140a2c6baaf7e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc04638e693f64824725f3d6f569ac2cb02854b97cfcd7ec7c0047995155cac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a4529e2585d28119cc24872c8391eaa70631e90029941f181e2509c5e0a1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91a8ffaceaffbde01e2932756897484ef220a7af8d93ca73fdd611f4dcf0ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf1c3d12bcb1cc73a316613a808abcd6252e425d975be82460d7bb0008331818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b230cfa3e93600d05d8334938122c4f8d26a03e443f799a20575ace95f3fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5004d9cebf6a45189012425f1ae83fd8f7cf0202780b1f856ea9b6d33302ca`.
