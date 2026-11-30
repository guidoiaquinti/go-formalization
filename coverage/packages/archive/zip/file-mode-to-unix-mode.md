# Independent review of `archive/zip.fileModeToUnixMode`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:360`. Switches on the exact Go type mask, including the character-device combination. Mixed unsupported masks fall back to regular while retaining permissions and special bits. The property checks the nine copied permission bits.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected preferring directory on a conflicting Go type mask in 1 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `94b0725d3e4dc2a435e232c5b14d183003bac4d576c92d002ed8bb5fad4a8bfa`

The converter selects the exact type combination and defaults mixed unknown type masks to the regular-file code. Permissions and all three special bits remain separate.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `a218230e275b353921093918109fc99a2815ddb9fee061baf6fb2b88b80e6d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7751c39d4640fec8b341c6fedf23b627a77ec0e9a49080bf118834a645fbcf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `507c90b7210c75fc6abc7d6f78c96140018668262e7799ff7166bf138b083d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29c27cb8ec5fae1acec5f2e365d778adf624c716fc47b90dc51ccde7e50af4c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526807a3158d6a519d56d39bf098e0f02480440bb166aed133f9e4918371b684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b3555a5d23cd61758b7c2d5bed7ab054f9e7894be33fa1ad61d30b0020d8482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6eb5fb9b11fd89c5f10bf5a59d526b162ec170a0d18b1141e1c05b43d38a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70a7b70624fcd3a136be329b108799d9db29dc9ad09e5bde231e5d26cfeed1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5138bbf058bdb1cfed48a855d2375a584274be69f2c24ac017ac91f4815cc8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3993b014847c07dd2548d8ad531e59072f65225b6b07586ade4da479a76d008`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50e1e4f3ac11656340753549c9d35247d392726c99a64c9d245e7962fe89b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f067e3c628d51183807395f5b00b4f53d53045bdff4994c838f67a5b21ec8ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3539430c115dc50236ece3478afc1bfb0d602420746d967f296b212e80fb0b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cac0a33cb1ce984bae7dae4a432d5ac0c2ab56e11ec1f827947e0346748b7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42221d0378acad8e73318991d933586d3ae5bbab363693952debfdda56ef9f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fccb578b2ca2f31a34e3f2ae6803241f4713fc755f20b8b019c07f8dfad76b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b0d6c495bf8e9d6d8666a9ba6f579d51219790712ea3e37c9ecd96888d0b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5379416dbcb9b72fc93ed0673d7cd632c7dfbef71e6638d03c72e8bc6010edee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d854f70a32227e11678338660479d4f21b1a1dad6758ade56ff8948f2d94dfc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16fa6822197d2e0c574e77c8cd8601882c22f87d240b7f6965789ce3adb5460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ce6ee2b7491a0422327bf4b0229e5981231005f54e1ee25c36a6d20b03fd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9e15e647d7cf68b96313b1180a81d3a5eadb7d2849dd8a02604bff3e9c564d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ce1ed16987af3c8f381b0837ec75614e1a1d144bdd5b8d7b80bb4da60b4545e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15aa62eabdfeafde5b04ae21473a5a9a30442e4d8d45d09125ff56e7dffab3ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d42b5b6f368aaefd7371969b5d55c384667b7ee2afd2591bc010f3076930d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b580735e83f47ca866a34d1ee489fd7a5f7065d97b4525c428a464243a041aa3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
