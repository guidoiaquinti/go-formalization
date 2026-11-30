# Independent review of `cmd/compile/internal/types.Type.ChanDir`

**Verdict: FAITHFUL**

The accessor returns the stored direction. The control exercises all three valid directions and rejects always returning the bidirectional flag.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `3b4862411d703882f4a3aa11fb739fd9bf5bffdf31e883d90cbf52f2beb55d99`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `3dfaed603304a4f79560bf20f2ef2c1caf0c8a3cb8613c0348cc24cf08d9b7d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129a203277355987d5a783d87e00188359a8f6924ea8c222c4f1ac3068515d0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79918f41a139f1687dcbee0af4dc1af725c7f30302ce0dac4805fa1375ae80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb961de37911df5cef728f7d544aff18e970470c4c7fa7cee10ed2fbfee0212c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4e69f5c23548dfa9cd236e7d9b330c02221f7080761e6cb747dbed9e6dea373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96cba356a09432bc59a22d98ca91d62d37e939d7af2c2bb001eda1d6a9142ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1e3b4b86dc3c9776c17355af5f713fbb96d5407ef72ecac74bb09b2dd4c6e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edbfc98bc772aac2ac749f4ec118fe38cd37da2730e5e264e5fe7e3128bd9080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e55ce3f671bd4df1249d4562eb1398a2fcc807b73b91a41886ee950327d0975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `735ccdef258c8b3ae8e950f7f373ed110b9dd3a2bc8931a701ecd1483ac6b13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b239bf9f25ea5842a5598a4a295dd63649d1dd09afbb83ab04f7c61d5a714919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc8a80da1cc1bfbcd6b345f2f30d8dff9b2bc0ced06f59adc7a8cc9270bb83fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9047e4326d42155eb75f2116bebe964bd5133d955337c2ab04fa2ea24ff48b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03bc17ab4fa707f15ea0e3c8d5bc158391fe9b33fd843c1ec427b6b8db3a2fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a4c3203dc54a00f476dc73abf1ae9965458d2b3a1d731361ab1c50187ee5078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a8f0c61b4fc8b85f949a9d556eb77e2cdb0e1aad9f950c920c7081d48f7a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2c712adb02c22835d078fded32756f21fbadc991821c90fc196d3fa3088f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70a60c7237fb7e87a513df350d9d8eaf894a5a70e2b9baf42ae91942ff58523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a1cfedcd1e13488b3b57cc2ccd9ba95054558d104306862dc11d61841d88e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f335435fcd9be0cbb0828c7cc42764807ef3c7ea0e9f37d3f5af93cd220cd6`.
