# Independent review of `net/url.URL.IsAbs`

**Verdict: FAITHFUL**

Evidence SHA-256: `63c3aed81ceae44ed7074986115134e3c7fe24495bde8693d9c712cf789617ee`

Go tests whether the stored Scheme is nonempty without checking its spelling. The model distinguishes nil receiver access from any defined scheme value.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Treating a nonempty raw control-byte scheme as false failed a fixed fixture.

Previous fingerprint `d513df6c72875a1429774770e8fb50e36e7cce34bb97c509372889fa1ab72678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cba3d3a877dba8bd94dfc0fff21b86f1d8327928f0186432ee810c754203222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49aa9bd5ee6278b103ffe9f8880a6ad3f4c36ccb732781703cfb7a16f0964635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380fb04337dd4350ea0aabce7207b446dd6e9be5e040d02748ca893a3f8664e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a713f0ed66dc824e2f3a86b5c8c85f471f8b430e769362472691d236709e3ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808ed8847f6b3c51676e7bb0b8d548f31e04c06cf4082fa91ca0650475750dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7453a554975d971ddcebb6b21871d691d72f442d6c97654bf7f28c81d988cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5562bf4d261de00af4af9383e2561ee698a4266193d4d9e4da9017c1096b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `325b24a0aa6e44db3cd687ab60c5818e703a89b675c1983150b734e296887cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1d90eff1c682bdcf0e9f937fd215c5a477a935dd2b8dbd7ae16c260dfe499b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def01f24fe69016c9bff418032d1824f7d83dab0715059bfa8d3f0faf15c301c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b844209bd16ac824ef75c9151d1f630202ffc644e90ad183ab355cf45ffffdc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `605af947ef1b74c7fc2960707e013d598c1cea51a18a38935817527c11a1f4e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e78ed2e48df21889b3162959221f2ee2056d87ae032524a7e35ea1c6b3f197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de25c26f5b3eb544d816b0c150cda8c7311c912cd59d3d42453c8d718f4a36d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3666f093a95bb9743a385e11a115fcb47b689423e6ac8d1af24e514026a9e169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1309512a469b3998594a25483f5758016752b3ac20537c756d7e9996ad06f719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b7c776dd57a89c27bc34775232ec93f9098b5f137e1e6f49e70e512d7ba6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961076cb6be49725ebe5753f958776941c4c29213801a45cb83f7e2b49a7c9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f990f4d72e4d063cddb004b68e5f0b9bad534bb08d24c7f2181ca00045b8962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd94e78fff0c10707fe45d2ed47ecc33e4b2431d2cdad045f80c7c92495cd42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfceaea4eb114e419be21e6e6a9e89339fd39bda42b0b0be9fbce8a1371bfe97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4c64797e351c27b53998d23fe3d877a1edafb2c70e6d834e9abfefcd2540d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21bfe7ef7c6d2234f035d2a842445fe178ed4fa95801eb4fbeb143721804c419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e2b904647eb6ba4568a7bf11bad522480a3da2c2eac43c530ce7f4d5ebd0e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed5999d6f0a7a5686cbfc4f6c21c553593657cdafdda7ac78c011a0a457900e`.

Tests only whether the scheme field is nonempty. A nonempty field containing a NUL byte qualifies. A nil receiver panics. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
