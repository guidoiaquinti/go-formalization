# Independent review of `archive/zip.fileListEntry.Type`

**Verdict: FAITHFUL**

Evidence SHA-256: `2ea4b6b2ca9323a6f1bfa84347bc2a6985d132a9597eb40fffdb0d10c35b7b8d`

The method projects only ModeDir. The fixture rejects including the permission bits.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `db0549ce1cb4ad201413969061c0e099b45f1941e87238d645bf7f3410054386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a39fb2e56517fe257a03f159f49f3233794813098f3df6cd080affadf5d510e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc7b85d7385cc6895bcd599429ab6573967b11e27205d0d2352c8b412495f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663bd5163370548add2cf051f75636dc7f4764065c067c0c02a5406b3d16e330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d3e0a263e3afd61c0a46f73029894089ec45a9f9400ebe769a42221a80e6488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ff8e02234a8c37b13d993832e86e2b0835b372e7fea0cd2b7081bb17a96dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e241a0a79b1548138f216454ee7c9f755a165249e2512e3ec91ed6cf5301f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda0e0fb6554a3d11ad9fb076a25a535534d45b9da85ff4a5b73b9aedea9deb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c5153bd4a2e5d586ff3cbb453560ca8398cd7bdc4efe10199d950adfd490d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a017628e0ac78aa938023e0074bc504aa1d31699c63022427cf79e90959c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b9db2496f4561b3984de05c52b603337956b8a4d3949c41a777fc690aee35d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30b9720b58e7565af81e5cece53ba503dbb59a9f0dc4872862869b9cb94e07c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a8a0df4f78cfe183b4029092c197b624641ec18d6a26114b963514a5fcabd68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f60456a561878763ee8856a9b885ed2ee8e0c110f8e0614cb87f762005524b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddfaa62564bdc8ee79d4c36d2414634f62435470281e4308968ac98d61d4f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f4bce715d117f5b53fa5392544ad5bc6b80b326eea5d59e47d384aec422cb88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd9431df95914ec58c6e4e1738b955385d7c624cc10cb63102d30661a8ba73b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55561ae8fd318459d203e2f29521a3e10ee5bcdf3e64c735240d74c0f6026f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a08d5cdbd8b60c54058b3af5674ee2458f0291ea8ff24f0372a83a099a5db95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `133d068713c8062d76996648f791574b8489c7352286bf84b0b8c5e9af5bc121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283ecaba3d2e7454d80aa71768c22ee92a069c43b17c6f2a0ee359998cb7528f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ccacd1ad04de47d91ee8de294d9a250c39a92390a10bd149fd3808d1dceee21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2ddfec103c5285d9853007a2f2c8785946bb9202b974af20e1a5d15ac5b168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c7fbe29e428a1fd8365e9df8e4823595636f209fb0dee4b1b01ee98d2dc8e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f78ebc218ab162ff1eb45eb2296a3f2ce68cb81f5d94eab0958e5eda1a851bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48bd2e5475422b9bcbfa75393f456ed90d0de8cfdac63fef41005ecd6db96f9`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. The method returns the directory bit alone. The fixture distinguishes the result from the full mode with permission bits.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
