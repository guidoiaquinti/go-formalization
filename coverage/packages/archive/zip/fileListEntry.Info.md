# Independent review of `archive/zip.fileListEntry.Info`

**Verdict: FAITHFUL**

Evidence SHA-256: `12ff38fa5b7c605adfba43fad02544040165ecd08079e7cc0d785ccc6b854a0c`

The direct overlay confirms the original receiver is returned as the FileInfo with nil error. A distinct allocated result fails the identity observation.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `a3dc8d80dbfb5aecc1460892c70ccd11f175906436ea4246bc0cf961551a4b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `debc799b5fb776478475505fb110b3b7ce220a633c5fc436361f315b37e32e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa13cb638bdccd21263a215cfd00b3d0af5cbab0073731bb78a7dd599dd5d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d811430f89e57f372040ce3648f4a7af8c50e0c12e24f4e80bd62c334169338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafe09b21399346f5b4fecae324e0008ef0da79a0fb1c3043730ae2efa81c1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f372eb0e0489e7109c39c570d1e6ad5bcd2dcd76854c5ee508640627872ed924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37241a5a36d0d751df1a22178eb4f26c7f1c7a2b8666d4a5ff4de48106f5a37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ea3d1455c8617b13a9160329f64a884c3e7255e34b268e6434a882b7eb70aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f685e62c680161c315c2edd04472d98d8c816e27aed28090f768feeda012d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097fc493b3f11c137528e24b8a8e6291f4bc475639294892c66e39e1fea91beb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0353cd8926925540b303af22b85074675e9a497833dad2c1b814043d97a14f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b835d50e06511c2047a52e4d663305e2f813ec84ef1fe3119f34c91ca9ebc52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04d956a48a8cdff2db00b9bd57caedbe3dfd57028371f981dc4c4f359db17f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b00359b6e128f0d877ee65eb1409af569f4b9b24c36d50152022263a157c84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbdd186a1d00ec36325eaf1b237fc0b7b190d6641b3867a53889fb9221489446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8f30392e3ea328f9575e3ff4bead5a93b5e27f7384b572d691838c8415112b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89802fffc8a8ff7e098abe461ba2388419bba1b0032bea00520602ac0c25cba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1af59fc1cf8c4c4b4e71b963d4269a70cec92ee66978f11f16f255c92cb940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152a0da3f468fb79caf8fffab81e0aa46687f2e7996662f8129f8d853ac2ad13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0f8de910704438b9aedcb21a12a6ddb41df707faef60a6f37640696c3aaa6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32cd8fe723a89dd644b12096a0aa97b3e9f428c574abf7cc07b3e2d0f0972920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e2edca771f9310915511297132f5803353c5c5bfb98504560cdd3ce8071436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `372dc98ed499d2d211d6189e573c53a7b917e6bdd46ed852cfbbf85840818938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67946874566b8ebaf9ad775ae09204a7c4436c286a30eb8611807ac0c5d97dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c77932e5e02b527f8becc48679bc996ecbf390ced26111a393d9b68f6ba82c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7918133041f93a57997fa94d32384def48e79403f6cdde73049f7fdb29a92ef5`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. The method returns the exact entry pointer as fs.FileInfo and a nil error. The native comparison checks pointer identity under the interface.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
