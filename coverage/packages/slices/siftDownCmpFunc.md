# Independent review of `slices.siftDownCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `1f543eb24d43bffbad435b822cec1248d4d902ee73834a1b8bdbfaafbbfc7339`

## Independent review, 2026-11-28

The source selects the larger child before testing it against the root. The control rejects comparing root and first child before selecting between two children, and compares the exact argument prefix. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `f7ec77c6e533dab36279d0a4d488c44e985ca1abf1f1e0724b13aa17dd4a573b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06070c3089ced21875a25d1b71c7e97e1f1446d12b486a018f8b3f0b792409d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffac845515ffb66123723c4293a0c92abea5777b7e4f36c8561dfbf38a43a246`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ae887f887bc07f29c500cb4ea3be57d21b1f4962bf088c0fc1935bb2c21065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c71c15322ef3ed0e3ac175c5df661e94ac6f5e6deba4df0cb513e8387af60d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4e8923bc4d5ef2b487b417e5383491587afa817dbf6a01d6d9cbcdce712abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed11a668b294e6a67f410cff99ba60792b0d4459c8c13111a0dc3193fb3202d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `983d9ec0f133eed123ece32a9adb6e0f124f794622e1802f171294ae638556b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f94ac2ea2da250f31411952d0c6d1d7537d3a2bc56769815e3cce0b144bc24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628ea7c5d5d0c3a7a6482d012bfbf8b4d74378a7dd8affb1555374c5b5110be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b478b35f551a638d315386656e29e7435e52701f9d096ca8b91e85538e9e654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5543f6d4f82b81af9d81354b52f20a73644d9bc35b389e80812305fedc16ea73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4bfdb74a770a2d944bd7f34479b66ea8d00dd41ba961841d7a09cbf163a338d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f86147213a909770abfb65c1f78b4250ee021278b2652c073f8cebf5be6f1aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7684d1ee58fd23574ee882442ba46b0132e7c4f1233c695b746318bd8f54de2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `335a72fe93b1bad9dc10835aaf782f83f24695f0668120584e730681e4d40587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e524e1711ca6df82dddc8a765e2f52774c9d8b2c121e5870911e581454555334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973c2ffff68ff0122eaa480353cdedb1a658a34fb913b1450add902516ecf756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a169ac57c4f9e4d92f039325d2814e95a97d5176a62481771e8d970a4a3304d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9028108fd21956b656f7160a0d188d436bcdf7213d10f0ce159820a9a918fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdb238109d48cf56f1caebd32342f285739e46ef0a133b144e7a0412a312e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d44f191d9f6f8023b671064b28273eaea427e2ae7df1e507bc39b908c57402e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d576b480c5211c3a85d546471cf69df1f7462aa2f41f1dedfdaf40e6baab95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbae3444f8d008af7e412992fcebe4d674b73eeb3b5a7d455de37d64e9c5648b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53071d29bd59996ea8dc68aceced40d00813f204faa59cdd4a525e4d2a85df5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea6d5a51e6c7c5808771f9bf5d8e0c13a1d42d30c6ae3da04f17e36ecbfcb709`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Sift-down first compares the available children and then compares the root with the selected child. The independent fixture compares (2,3) before (0,3), exposing a root-first mutant. The sole-child fixture makes only the root comparison. A panic before the root exchange leaves the backing untouched. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
