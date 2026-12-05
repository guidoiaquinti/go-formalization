# Independent review of `bytes.Buffer.ReadString`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReadString.lean) · [Comparison](../../../difftest/bytes/buffer-read-string/check.go)

Evidence SHA-256: `e437a19044464109fa4cde19e61ec657ed8d1be6dbd9c1f36fa7346b7888be7d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47582aa1de2c43935742d7e2aa4a954a5c0274e04009468490182d0fa4e8bf4d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a310fcf386625f5882e2f49e293791db7df81ed5e5134b04d49e2d26ec06f915`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be13d49af51cd807f8890c888f1c96377bf459bebb2f515e5b348aa4c5b3440b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8f6851483891f1f93630998ad7958b1f28e7f693ff14d3edf81b636f0520f35f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `94af1237596904fbe86848d72459da02bdbe5161779fb8fc3f8633ef77da4488`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `863390525f5e067a061d978e10832fb7959dc822e7dbeb0ef9451a0cb1547b1b`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3144fcee05cc9c490bd166ddbbd6aff589999bcb2717b12643bfae0cc282a170`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `012a10ee413c2af4f7f864394fa66d241094a9d02202f06f2c5c868f55b78493`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `610c0c3d8bc11fa711ff43ec44f26dba8977eefb0183039835a56f7614a93be4`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7dd8f77576b3f8433cf9bd7f9b4b1075b58525e0b37191acb7703d3897349f98`.

I independently replayed 11,525 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64. The registered control passed. The reviewed model, driver and control match the integrated scoped files. The fixture observations and mutation results below still apply. Previous digest `400fdaebde51929bcdbe29a1846e9cb2566594b63b580f808671df77c6d42404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acbbb2fbc38d3993dfd62283387c5ffe2012ab4036c9e64f77428f35b1014a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c6797d360f5a0f90d8daf5ee987a5afdff8f60cfdb6960a19076067b4ff0e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a56cac8a905ac13f02ff19864033ec9c2935bd4978b3a5d6b2a9512f65f937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfa16ba2e61c4fb20819ddb37eb6cd7cd1bed7b3bc179f2978b2667c195d09b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5ed987bdb53704498a6ea4e5659b61d2ca68975e3b2ffac9f4b7ba5e96de15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71a8dec502d29b58ac0af647c43a203a134fef7969de8294ae61ffe79354f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3511e5f097b30fba5ee496bec5145a96e5f756b5a50c468094cdc941c7519ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `315af2f995553f3bf3bcb4cf294b7ac3d8a2922331485e86f732d2740c94ad6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d3d5290285753b22170e7b6246e653764a12833790522b4ff2ada31b358686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec436e30a09fc233d9cf138003297edb0d887c6852c517ebcb1e979cb454e7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c1369dd531d8b9a45b2c617d64570380f8c08ddcc3e1e52eb651ac4813c1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83eac04cafa58241e9c197dd014039675e79da6915c2975671588a3ada2839cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b38cb7421f391e2577ebc76430d397f6318e5815c9c8ae154ade49598dc1b79f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3133de87d5146c1664a07a8a215735a486480ca73191b65beff4a56bc6e2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1018f82491082469c2d369c1af0492b8f3ed4902109334614b8fdc1c203091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1968aa60027c69c264083e11a765e1962bdf24369b1b522c792832742d8c1ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa2d1446577b95b42cd925c1dda79a25d593a2f0dec92606bafe92671d8f526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5518b6624093724fcf704889b23f7ecebe5f983cc6ffc8ff38545541d5a85796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947e429161610d7709e3981eda1d41d7b7cc983d0c260cf83b935fe7c3e47ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea0b4614531a815afe954b8ed9609043a30eba0b3daf7f77bd90ebf64d02c0c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37566679e0d3b498b56707f44905245e52c478885b2c814cbf3193a391007d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2bbdc37fbb595ac43d79054b0db760dcbca6d149f80de31101c1db6c6ffd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac8ea5b8db45572246fa07f97cbb8583b378666438cb07aa44ee46b3924da67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81826365ec202951bcab62310913a67692f608f0efdc7832535169f05313e153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1134911e92ec178ea4e4a1ef0f5ff97b37e496c09f30f3d5baaed7f87e551886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93c176dcf6608278e0dba681e0de35189dc2092ac79c0244895004b319b4de30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fb7a435f80b67f271788d26d3defcaa355cdaa1577b477459da65eb8fefca53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbba85d6a3e0138ac4c51a3ab53d2f918bbe2f12f80098b46b393921bfc407f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43faecc5cf4b2de73f33492d349a80a3feed371051b263f54aeac0ee40615b8d`.

The pinned Go 1.27.0 method converts the delimiter helper's byte slice to a string and propagates its error. A hit includes the first delimiter after the cursor. A miss returns the full remaining string and io.EOF. The helper installs the ordinary read flag even for an empty EOF, without resetting the buffer. Conversion preserves invalid UTF-8 and embedded NUL as raw bytes and snapshots the source. [Model](../../../lean/GoLean/Bytes/BufferReadString.lean)

Pinned Go and Lean matched 11,525 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven independent fixtures also matched, including a delimiter before the cursor, one only in spare storage, and an exact last-byte hit. The public control preserved a returned malformed string after mutating and reusing the original backing, and confirmed an empty EOF reinstates the ordinary read flag. Excluding the delimiter, preserving the previous flag on EOF, and suppressing EOF on a nonempty miss each disagree with a fixture. [Comparison](../../../difftest/bytes/buffer-read-string/check.go) · [Reviewer control](../../../difftest/bytes/buffer-read-string/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
