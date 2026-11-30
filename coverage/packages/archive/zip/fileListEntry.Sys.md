# Independent review of `archive/zip.fileListEntry.Sys`

**Verdict: FAITHFUL**

Evidence SHA-256: `d9750edb61c72e389ece503c3adc5ced6a6f47b8bf6eee8cabd3815aa7438410`

The method returns a nil interface regardless of the backing File. The fixture rejects exposing a backing object.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `5117f52c0bbfa470941f1a0a40ebdd08d8cd6f34f09bca36901f7a92a70f35bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ffefdfdec89fc8e3f8e2924449b66fc120a3a0578dc04639585cfcfee134d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef2d5a0040bc975364a7b42d97b33e593fb51512108ac9150dc21c732c9d51cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4130850bed0205f148b2f8424ce3d704cc7970a2c8bd40c1bf69182e38b19437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db65fed82713db65e57c81f2333d541edceb34ba9f82a2fb42befc8ccb6b571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4de28890ec3dccb0c8de3054d58fda148bd74d9f5f4e3de53dc3679f0380d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1877c31b2eb7a8a854773e398bb73f3b28a16203accaeb6edfefa48ed071b693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dcc58895b0250fa5c77be128060d393db2209f323fcae61bab9228bc5bba9ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6496e85b2529a045c338091dd80fb315a7ef16635732789b84b21a1f9acd5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081c1ef8af134c2ac9f510914070e817d79b0a264ee557337207b4dd599f9e42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa659573dfc96edb76c477a7048fafaf94e93d60955fa547e74e6ab65735423a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d6385d29e9c1b296c61b1b3d4d2837a75b8d0d54e7343c7a2ed90655c1d7a30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337f9ed6d9985cda10b53deb49de474249cb5c16f201dfba5cd95d2cc12427c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40b93040edd31b9149c6891ad5712e0882befdb0d197431871602d1b7810141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea92b7f12629fbd5e708a184410c3d087acd306a0db3f56a298909e9441c3cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9a066e89b530b7c8e014e787d1c11cef7bf945b01ea531fe154aa2f5ac8be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12512390828eb4b11cf6d398055ce7a42a15243c05b7ca02c6bf24a14a6113a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39efb76e1e33f9c70d3eed433d5edcdc8badc6397d0910faf95670f2f8f548a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763e6d1660d5848b380987c6a32b936b96570d605a26f9ed4db65dff9a145fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7babb6c0fae2c0cae41f42ddb5faa314a190ad58dac4ae37aa826be019f5674d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5c632a58aa0613b077e763ab0d0ffafc4f5fcac7f9643175950dc90ee95f124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774bf729db03bd98b161e91ecf1cbe9c6102440b2990af6f4604ca028a5f780f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c37707b382fea4b106120c2fc81d0ffe6df5e5a04577e495f0c7873f50a2057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455d05633eeb6ee2a655c8cae7b7b58c6a3be0e8469bc1671bdacabd2dcf3bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e727f01242a4007f7964afd1157aa6d4c2874a1a35618d7c018fbd3628e68c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b483b20ff99dd2ec53f986b76d09021bd8c950ffa25969ee8094a3471b60566`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. The method returns a nil interface even with a backing file. The native replay checks interface nilness directly.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
