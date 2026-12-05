# Independent review of `math/rand/v2.Rand.UintN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `4193e43e72976b0b5d3b91df5e51f31c4f2d99205447f6b6957729af7bb66536`

## Independent review, 2026-11-28

The Go receiver validates a nonzero native uint before delegating to the common reduction. Lean restricts the bound to native width and proves that zero cannot consume a draw. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `197693b8b5cf36aca63bebc10d8d6a93f118d5f017b6746ea4e4744de3b4b361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d1b535204867b2057c9fc2548d4adb97482f25db2dbed04c768695d401039e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33188d0a7348f5f85c7d07dddbc8f20b57637f6118ac20894ae76899c5c80c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d53555c7286ee459811d0fbe7acc1d0528627150fb5ecf894863622d8eaf7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b07f23b6cacf10a0172383f52e1a1d18020b94c4d0c090a171f7eae05865d8ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356aa9789b588e600533d85fcadc7b89165b8d4adfc2b09af48c57aaa9e26ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a782659e31c43159e3b9145070d5e6c04554e50906238c86a1ab546dc08eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b8957ffa7bb3675bc1a7f1995f1cb654da98997f151ef8d571e12e275dce36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de351a8924699ad445652902dac942079963383cbcf793922dbf36496c4794d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349929589ade82cd08baaaae2e2dca46367cb831fa33a645cac5b45cb103764e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea90237c0eafd18af45cf7cad5a1137ad8214f0a472df3b4d7ef1d5bbb00d099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0398dd3e539d755d604fe81adbb2f78c6d52a368c77e400656fa660a617240d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e03701c296ec6282c7d97d85a22f038a4f83b2c4d9d2946d99babc7150cfc61b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9517db1da4746510ef0ecbe77c63f54d7bfb7a70ddd4d25aac0a95a52f7c385c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dcedfac46a57b26bb8120f7f9e634f98574b75286b72662d099eb28c6e9b121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4c18f9cdda0947b09d837c3ab2e6d8e5e7d236fa4db9d5b7d9ebcbd31287bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80e1cd3153cf57d8086a7352f53a7cc58ba9f67100fa25964af7f038fb2028f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1545cc55896a9cc5896d038adb7953d7821bdfef650a508efc414be39e6fbde9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca19f06fe41d9a728b42fc16dd9b705d7ff447f1422d4cbc2bfcfea0cef7334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac1cf078cc9e8b096282810e5d88b3bb049911c47df82c62d7433d4f1debb1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab3b62d5679b511c4d399735ae70d5b97467af77adb8d3f7bd0a613499fcbd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075c92d47548745f38b63ff3302535facb1fff7ed5ad16b47e5974784eef5b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5177b320c4f299e379f2e45f8817cf04adcf02f98f5a966303cb220d75cebb71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deb880e5fdead3cd5a99202b1dbb552aa2c5a0e662df8703f9430748cf2f5c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b746b9b3abcadfbe11566f8907d1884542be0620f545dd29d36d838795e47ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636ae3bbfa11dda45cf3d637acca1e24185dc8dcbccd3e5c6cc7a58ce342b7cf`.

Native unsigned zero is rejected before drawing. A maximum native bound and small power-of-two bounds keep their exact draw sequence. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
