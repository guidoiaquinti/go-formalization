# Independent review of `regexp/syntax.appendNegatedClass`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The complement of the complete domain adds no ranges. The partial complement fixture checks both gaps and their merge order.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `0930184e38978325acfb88a4801494ca7f25fc76c23f4eaf0f443d990e039315`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2cba713e7a674c93bab1386fb12186d43f1d3dde5e8d71446f5e256ffc5630b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `17cbf250aba324f67441c8368bc5f8a9111931522f6e08b48c6ebf23ffe438ed`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `239a636f648044f164cfc64027d6cb64e0ae49c2bfbf230382fc33e7294fabff`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3293e6c11812a4d1293ea3a33b4fd5abc28ef9c41e58ba611a267dbc5cc43a6e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e04e2cf2a093f536eb9cfaba58fae7fd3233758b3c586dfda425bc67427b8c7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e180125ee5cb2c89cc7d5779db05c95a5cc567c126774ec2bbe0bbe77f9195be`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4f7a4d18db91cfe33c8cc4c2fde46680326a249c7a5fd5c19886155f0a9506bb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `79fb83242263b54a3fe18d3b8dd552216ba0e389336cf2ddb3e33348f2f62c62`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `6285fa5fd06206fbb5fc48c1e02b9542ce1451ac8d3ac0107bac5ba8d091add1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd4eb125111cf1609fea9731337b83f27225db37ad099f71309d76ddd28327d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92f966900b0a121db7fb4f114371c75d83bf8b726ace410a97b17196a35e2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feda64bdb5e73d997649c3197a130afccca1b5d8da37f3409325fa11386cb2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a3a626545c8d68ce03d235c0fd5afefb454b0b7760f514b153113a60e45d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bf0baf5a22a584063c0328ebc8fa1fbf3b7c5ef85d4551785f66ae0796c15c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a4dd8e62ca29f4de282d6c26cf3c83a57cd86bba75b6a8ba5214c628f4edb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d807bf6fad943310d6ba5af83246429da2fd80e615f2b096686dc71270900e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14494b6f1f4a7b52d3c9bde8bcae6d3dd8ff55fef12fc29553cef950fb08b997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9e47a49b2d4b2ed7c828f3fe9d9ce42a59282ca78b6fad6d8b5180ee699ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c95ade9a66b9fc0fcb6aeb6dda16de2269fd68da182173a15342db3375f9f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a87372ca9b07dee4ec2cb5b480b81c8904339208efe63967f89a59c37ef7b903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8f0b3238dd47e09b5bfb1a9d847f822283a7e3f78dccd56faac702a08f6cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e517c05944e8cdfe7db581d69a6b406969eb3f2dba4a344a711dc7768dcde7f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9978bf8b7b2124d374cffc033a5ee310df32c88484353fc78e61550d3065267c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cd71057c2f4d2c16d16e5bfe8fc6a4698a813b7a301cdcd536e24158bc79708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d11cdadba4e423a842eca0b87d79e74c4b0842e3e14677c123372ff205bb965c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7449faf6f27b6166a23507f7cfdcd575c683a1cc1e0acca2c783187c0000c689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e388306f683ee0963d065a760ee8b18724b00d75cdff9fd6f0e643d9b516014b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f9acf0760740f01c4a4ccdb75399b9247d13840d8f3ce25e0b75b2536fb3114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0d356890eb69d62d1283eb272bf379f942ad76ab3dcc3b7bc90b0f8f55dd34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b05b4797e1a4af306daaa331ae7e8d310a9b6e3bfd19bf53d0583d992e7cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecc398bba732185a6862f5351e99b4d3181cd4be6b85a2c1e22e182ad345543e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `078aaf1baa47ab2dc31e110eebe4fb36e0b0748e7f3be4d2417e1a00bf9acf61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c61badbb7acfe5e98449d7415f744de0420fe8d3c335e523283bd2c269c12d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59c66de43b0b7ae56989f0126edf8a87e505a86b67348361c95680ca01aa809`.
