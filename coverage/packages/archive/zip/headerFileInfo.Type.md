# Independent review of `archive/zip.headerFileInfo.Type`

**Verdict: FAITHFUL**

Evidence SHA-256: `d46e438332141dca191f83c7df7b5c309794ad56a41f9a3ff928235add497db0`

The view masks the converted mode to type bits. The control rejects preserving permission bits in the result.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `246ab568fee65626e673cac48d585b67d07498cd8678c51c8c89f41046a404fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c447ad964a03c287b6f517fbe248109996055ff1dad811820b0470b1a06935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6cb89b1c8d9f7c70755a004d1c67845df4cbe61ca1415560599759b689b99df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893aa997ca9ec69858ccf2563a1d808154ac7a941adc4c182cb98889df194608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59144ce7ff426e550d1e38ba20bbc0bbc213108b1d3566ccce71905ced40c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57088f9ff037930c2b8ce9fa6b9c2f4a0850b3fc7bb64f75158b5629bc30ca0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965876b8aa3d9ce92f26de3f954e6924d156f4efdf9348a31e07b9173a7dbbf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709545303a18880e9234998ac84a85957c8f8a3001de72cc937a78b2c0647382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db410f24a060cbb3049846c3bc9afea3fc2e8225d3b00235046e6f0f2401790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e61365cdcddd4e31e022ef43c4889362317652d0ebef990facf4cc46267b0de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d050d9c724050ffbed2dca122d8184975af7a49c18a31e139d57eafaa4c85296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141e82b6be668a22ce2641eb10acc825b46e38a9d7ec940f7f7d135c712ed39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4601e20e4d48bd9f398c15bc490edaa906890c8f280b66e0484151a8821c8fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d52a7efa658ab5a21cf4765eba222a379cfc7fd237386cca958ababb6548583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87eaae9b035b5943f10470328b5bd558b628c76f7ade4e606a43fc799d078720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f509baee67c1226d11670f0edf46c147400fde27a7deb9db0ba295e3fc7df3ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb3bc497561e25abd790ba53f0010f05aa5598da880d018538bff8746c2a884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7664e30fba1dc75e338d1c61659f603cf6520e957d6f5e1cb702baf45b56d1c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a3ab475a1ce79c48c90c6faa16e34c5c215d68ea0f9e47c36abff76a662ee88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4382f4ddce15e6f9faec9c9805d6a2de28352115ec48d48ed309086369e7e03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd69057fb03a3df04e0f55c3f3929f1ed9e4b47eeafe2cec5460d15deec4c628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1108a9952498dd2f69ed6525a8991bdf555d7a1139f336fab6406bb3f683b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8334868904e8eef87f14f23ca62e471ba2aca82e7c0e4d7bb1adc01e3e01517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8683ae8869639c863c75d70df5373129f24377fefefaf6319c527671c38f9b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c220c083957ee0c0f38afff6d2f968efa05293eac732b80418e92d5cdbf626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71735261ba73cfbe6bfd252222b0c037ace1394068b9407032b16510c970f3c`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. FileMode.Type masks the live mode bits. The independent Unix fixture retains both symlink and directory type bits while discarding permissions.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,520 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
