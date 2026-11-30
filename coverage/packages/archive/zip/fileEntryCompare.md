# Independent review of `archive/zip.fileEntryCompare`

**Verdict: FAITHFUL**

Evidence SHA-256: `8ebb423c0c94331ba671ce47ec24924a8d40db7e770a951100e52585b9692cec`

The overlay checks directory-first comparison and then compares element bytes unsigned. The controls reject signed-byte ordering and using the final slash or element as the primary key.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `11ffa0cda5856d3fa81f460105a5a8520c0e9cc1c69037519be547e39e45817d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f1fe270dc574adb2bd4fa050c90e9ac11e43c9b2c3419f53774b35020be2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c9606733c22a33e71912ab7ad0a0146366a618fd8efea14a993ae2da581b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16c1e9f37767bea5aed3c7ec1fb14b9a037a3d4ff28f97c942ddce27f0e8192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e350d49790a279d94f0149205efdff955cc094b1b5d051cb7b526f4e08524edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8ba68b49e2558d69a3fc1d157a0d0ca0a1292614fe840a1824608aa1f535ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0c9f2d13a6b6ea33018415257292061f4c10ce55f9cf35d0f5f4eebc9829dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabb0de4922f89e26e52b5f6c860e531fd198f82386eebe952c1311a3abc6719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82341977ceba236adadff2c894ac5426c4203c85ad71648f2eb9d7accddabb0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8298d4e6d0362de830562818ee3a909da5122931fc946181965109966b4b5689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676c4eaa32e1d61355210657517b574b39be0d8a20104d107c46aad1582934be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e6704ea2c8046bfe5dc015332ab38a94b60e5a279e476f216d8f6174015081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b0bdd884be3ed555e0acce31e2104b92fc215c689b1d5a4e8c359388ffbb53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6dbf58923947de3be4e78b2f9709a9f49400f89854e5d2915f8558cadff567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cb0f05abbcbf36fbce8c60bbe99c5696491dee575cd0df61283dca7f80b76f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edab87172b543c2e5c1eea8d9b3f06f0f4bed970ccfd9091c46fc6482ee49ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b6eec187156472079cf707ffe6d1715bf6d098f6e17980a12f8cedfb193181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f2518d46a25620125352fba5332153a73c827498f03d0fa123b3786812ba254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a399d7ac75c123c9adfbf43e2ff9a386c566a800b58b3f860712bcde7adf478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee3b2d9daf4c78a50df4b616275d03b889ca4c978647a4a4b3f35ba56027419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5589b4b4a73ebfb4373b8af6c1ae57aa576b0210a5e6cf5803eac405ee720a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef1c6f573bd3d1a8bc0353a0d6efafdc0ea86a8c047506ffd88c618ab2526e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1d71762a6375eeb31f25283988eb0c369c9da401f91f5150f0914e6d0af31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0c008c02dcac7d2bf9f30ba487cf07adeb8cc8b6ddcbe1e13ea2ecca0cd341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea4c24f1a5af0dba0e8dcdfc78ffb5f05b6e7fb686a954c559c51cad76166408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1485892b1dc0efa3d9f583f762a47b6a51795b51fad4b4a982a8da0d1610c299`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. Pinned source compares the split directories first and compares the elements only when directories match. The controls check precedence, unsigned raw bytes and that a trailing slash gives no sort distinction.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
