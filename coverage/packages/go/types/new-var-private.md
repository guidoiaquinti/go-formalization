# Independent review of `go/types.newVar`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Stores the exact supplied kind, raw name, position, package and type interface. Native also checks fresh receiver identity and zeroed metadata.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected forcing PackageVar in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `3f4b46e99f42765e596359cd5f11b6121b5d3abde99e83cec83885b848a7da43`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `58a7239b97a9e74d6112f3703ff6306106cd3caf881c8fac3a5e220c23e104e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b0acfdadc97d4f5e24997d6e7fa644a4ec625f473210cd38ab543f58de3e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a2bac1c5e8b4232f6526fa8a381cd32a1107fb505dc2661c36f162274e78965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab1ffc7c442879fd7d376b37a04273926febcbbe3ef3c3ff904543f3cb880fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261a8a0ba1491b6150e56657fd9145eaaccf260fb046c3e3e66966bd98c50726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24cfdeacca0a7d1636dc42512f5781c5cbd7aaeaa7fd59d909cbb32e595f8e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ad38fe87828ae709803fbe6fba196766c351bcdb4f98020238aa6d6aad61c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a66768b211bc1590cd3f84374f8bc9dce07e7c5c7bf73d445fb5b096217111c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63237911669bdd51815c9f08e111c6afbcf3fa72340f3d909230a13f08deac02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4138b702b3e04fa043954e49b596552e8615896833af9e5bfef14cf2e6b6e16f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac7a80eec5fd18cba0a15abba2cfe79e546744c6e73619c37bf7cc5c74f821e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `770f5547958e6cf298ff5416920d68f4d13c53b0bab10741e34501743d2e0e21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff63cb0c76f8bce20db9efbade03a3f560977e049b3ebd23ed71caa672f0013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ffb649752370f91567081a59ee979ca0fbaf164a0ba31b3f3ff986d41abff1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ea5f0edb36c7433c7c4280f1a8ed78f93666445c563ddcc896f4ab2a234847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f22b2131e104ce0dc67544c0831c4f66a34ed4b2e221639edb9d3b8f8ed68c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1406c16075d70adb76dde4ecabfe0c53f8f6eb8c13c4dec2ca1aea12252d6a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `529abf13c6c62443719fe71b885d48f41b4fac622df5faaf22e528f36e028be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3bced5759a8bffba6348d48a302f5523d70de33e515650d34e55d4e36caa99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e0aeac96eed9d2787760ef572bb3012707c58e228a4c682fb1361930936664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c114dafbaf031d01f1c15fbaea9aa24e0da98cd2c4cdbf66fc1b769ddf708a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d07675595528ee90614719bd245484e933a09a6a8f08342d03a1a451fb8f20b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10cd557ed3d7e9b928b00e5028b4ac05c4feeae312f97807fd6f9d17cebbbb4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2220784b21207686e75bb8ed2ed2c05769b7c050339e1662eeffa2d4050847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6dcc42d6918ae088dcb7ed91a0e0c492b9a4ea42924b8fcd31fc23478604fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4bada59e5104b1b06151d75c7a318921573e4e16952e3a28de409a8faa079f`.
