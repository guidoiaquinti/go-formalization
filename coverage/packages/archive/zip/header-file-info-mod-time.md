# Independent review of `archive/zip.headerFileInfo.ModTime`

**Verdict: FAITHFUL**

Reviewed author commit `efb8dad` against Go 1.27.0 `src/archive/zip/struct.go:185`. The legacy DOS words supply the return value only when the modern timestamp is the zero instant. A non-UTC location on that instant still takes the fallback. One nanosecond after zero uses the modern timestamp. The native result has the canonical UTC location, and the modern path removes the monotonic clock reading.

Pinned Go and Lean matched 600 boundary rows and 60,000 rows using seeds 17, 2718 and 65537. Four independent literal cases passed. The control rejects unconditional legacy fallback on two rows, seconds-only zero detection on one and retaining the original location on two. The independent native time.Now run also detected a retained monotonic reading. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/header-modtime/review` after building `godiff-zip-header-modtime`.

The scope covers nonnil headers. Lean models the instant as seconds and nanoseconds. Native checks complete time equality, including UTC location identity and stripped monotonic state.
Evidence SHA-256: `123b717b293116c1233ebb3b6dde2575f3de6739b2aa12a76d6a6a7940185115`

A nonzero Modified instant is converted to UTC with fractional seconds preserved and any monotonic reading cleared. The zero value delegates to the DOS fields.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,600 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 1, 2, 1].

Previous fingerprint `416f03c01487654534cbc34e65fc0c910db4dadb58d0520f4c4f663315e3d377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `683bf650a031322746d244d843218050d58f04dc1093868e7e0e6deb424f4082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c65e8691595404d27768d8ac2f6115032f64435ac9d22c74c6cc33a05d66e18d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb964f055492f3ff53cf81102086f74cbd541ef438a3c86ef063fcc4014edac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1ff85ffa6f104c19c9a3c53ca8d32e61f721b3608860de53cd048536b0a62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b059954ab9147c061b65704dacd024f07fad886027afb915e3702d36c87e862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d438f05faae9140bdf848f01eeee95d48b33ccfafcb53a9d370b3d309a6794bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b856cfcfa5077e6cba6139f31a23b7f05f14e5093d76fc0ae1a8c1fb99d55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d9df2b25148fab156a32c6b9f67ed7b5b319a780b37636358274263ed0a107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47fe7a3104650e7fc7c45030a50a11472d7b71d98f18315cd11ac5b20841ab1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e964e3c40d96b17136551d9ac173734244d600d264d5fe5b7725b6e84af20d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72894091e64e750b82e920458eda75e0c5a3f9805e79f4a9ca30b94fa9659b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c949240ee8332470ae284fb317e22ddce94910bcbf9a1c3a0df36f731e7395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc969f86f657c747e193d54aa68810a9602619a476bbc1a71d8139b3d7bb98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bac24c4ab72df55d0c263b44832b75e167054b30c237c3d6953a5d6443427b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b9a6a9cbbb2d9ae32e030b2bb44c1b196c07cc7b1da0554df260dc5faaa737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423e7ec374e15c9868dcad94424f4d0dfd6c81ce99ae627be8e206f5c3af4636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31caf27fc4073f27ccbec2ebfd080521cd694f7ecc26e3509fb2bb234b6323af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f447fc84422b4a586d59e47b29bc3b9900a9ed8bb4ca5609bfb853a0a1b4d775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ea7ae1f5e3de8ddac9adca76f0d78f88632885d3b5d5661bdcf263154b0a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ff7e04ec565446562e93d7930ef04938a08ec6aa0218be2cd007a8eeb17a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1040fc39230a1f710af37e069ddecdac9580bfa744a81789de077fa0c3510409`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c4517c8f55f7a25308c121272c13e0992fb48a5e225c590f42995a4f03a2ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15eea5aacf708ca9feaf2dba4dd1767990a2c0fb92fc46daaa6b9713754392e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd82208eca916b734faa1115fbbbbf4a5b468600dc24acd30297d1c36159f3bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28091a1100d19c1fe6d920a77d750caa55fd2acea492d84cc86c6a00bcc3dc3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
