# Independent review of `slices.medianAdjacentOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Median.lean) · [Comparison](../../../difftest/slices/median/check.go)

Evidence SHA-256: `b06c8acc6d1b95ab20413415552f1ffafdbc5b0abc43d8d8d190d08fcc182504`

## Independent review, 2026-11-28

The source supplies the adjacent triple with the requested center to the ordered median helper. The differential checks selected indices and counter effects on 17,497 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `cc2ada04d4769e9468aa81b988bf08f0ac52eb1fb7635a78cc6907b61823e34d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23190b186f54f19fe8b63030d2d8f744d4a45d4a2f25fdf717633c325375330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed3c454c3cac89fd20da43bffd684c9b10baa05c100323b4e82224ea6b6b54b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2830aa427cfb82f5f9b0ab3f957a3d3e79d24e3f80851ddd5d036c7a05dfe84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8b6c85b9b854974b9352cde705183b919a3ebb1be42b76acc9b40edb8fa471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f36b6255ce75e04b430e913b07220392b495327a79e1d4fce8bf223461401a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9936c16e04a79376185e804feb41924fbe033f48320771988d274dddb8cb4114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6765a7ca2327ce4a2c0472628af04023e864bd160274796d53933a3bd8751a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e562f8f5daa812711a4c2a139d8bb79ae865a8840fd6bbf9f557d92cac9fd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8365a08ed64087cd9180057a8e1d3d7992cb1f5434e37c40c6e46ee1fca08704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f06eab40651ee8b6462b8271faea5e1161dd5f8f6262b3f7afb08ac58f1912a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff7cf9a91c9c2e721f7e50cce244c1465e76248c090412fb3aa248f0677f7df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1eeaaff1e44f251a58c573874f6d5a271abfb48a18075f79d2ebe4e535c3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `450a278e7da184dcde2d290778461e3dab3165928f4d984840059e98b381142d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f638a9a48acd383a41ee0d10dd9dc576b8d14c60768ce29bd7a23bda6187711c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129c08d93b8e59ce86a652dab2780c76fca6f2e213227d31e34216aa4d0c7b9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275dc64da4b22355788983f64a794424619cf27a0d20bd202a4234b22bebedcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `670932bccbc557b0334d79f71b0241c8f36f0db8bc2c58549cab0a764fcafe12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95841e1203fbb452cfcc7271b3dd4cb496d69f750bd8ab3fb927d91de8b71586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef46e115210c5da8d3a4b6d9f02d569fc4bcefbe9754d0f592f736b394adb064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628946564b559ea0b1967c2871675eeb813f7c3aeb972ef2fb06b1276ed1a7e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb0c29bd79e54d92ccf7156e6ecfce1224bf62ac847ef604b0a2edc864b038ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23643d59e578fb7ead37d6fb2558568da1bcc4ff1c6cc66dde0b97e1a2a28b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `766aa4d5a43edfb5c0b1cfae467e7001e75f7272c9e5140ca7199d47f8561c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d3a890450593355e4014898aeb8f12b079d2d1ab9c9e859933198476fe2597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43186e908d798fe98bb15aa15fa25109fdf0752d9d0b2da7147c858785fc5667`.

I checked evidence commit `ad94719` against the Go 1.27.0 helper and its `order2` dependency. The returned indices from each pair feed the next pair, with the second index from the third pair returned. Each exchange updates the counter before the next call. A callback panic stops the sequence and preserves earlier increments. Each adjacent wrapper supplies the original center and its immediate neighbors. For legal indices the backing remains intact.

I ran `go run ./difftest/slices/median` on darwin/arm64 and reproduced 17,497 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. Five independent literal fixtures passed each declaration through `go run ./difftest/slices/median/review`. Two negative replies followed by a panic preserve counter 7 from initial 5. The callback trace `20,30;10,30;30,20` detects an omitted third comparison, and `20,30` at first dispatch detects forward operand order. The fixtures also distinguish general indices from the adjacent neighborhood and cover nil counters, ties and native counter wrap. [Independent control](../../../difftest/slices/median/review/main.go)

The native replay uses valid indices and neighborhoods on int64 slices with native 64-bit counters. Arbitrary comparator mutation, invalid indices, concurrency and native 32-bit execution are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
