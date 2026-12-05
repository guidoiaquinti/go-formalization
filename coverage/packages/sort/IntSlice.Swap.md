# Independent review of `sort.IntSlice.Swap`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The indexed tuple assignment is checked for both write effects and invalid-index panic before mutation. The probe preserves the source element representation.

Evidence SHA-256: `86ddd5728421561c232da908113839f21a36edeb1b60c79dc954b2dc24cead28`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IntSliceSwap.lean) · [Comparison](../../../difftest/sort/intsliceswap/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e528820d40a32c9c5ea993feef9878bf09fbc6450819c3b928815c278b04d1ab`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f5f2b8d43a47269801878c4cd285894c54a8eb08572640f9d0773b8532e7b1ba`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59211f995215ccbbcb856551181af93ee1229d3a52c6a09c071e5c84d6da049d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f2a99fdfeb3b9ed290f475205e3b4f3f65e5b58c18681383a22a12c54f97130`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `85678ef2975f7cb2678ae22748aa637fff59338fe3eb6afe3458d4205bce3818`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `66f9a7a8ad5284d85b6c9c23ab48fb9fa7b858275cd10d95c00374614b1bc96d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b018693f544dc7cff98102ad7b08abf1d3ec33b17c914f574b1e67fcf66b30e2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1c4e2f79640c3d323351684c46bb37f4efbdc4f045bbef5bcde48ea9ab9b9056`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6cc54266d4fab076aa5d7ee26f3d667a843847bc4dcc589db1465d4d0da7c741`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `db665e43ad85ecea98218bf39dddb30bc7a5b99758ba4499042e0c673d3880b5`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `55c3617113d883d2cf57424df0cadbdc23574888064aaf97d6ddd269aae01f5d`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9d2823539c1e00771c20fa0d19c2b24150707f21fe5685afa9a326338c2979d5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `93565225e5456844fda7d7f95cfc46f93db42a6947e99774dd04af39d880abaa`.

The tuple assignment reads both indexed elements before either write. The control rejected a partial write before validating both indices.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `011240dcbe899b4c5fe159a21ea9c4f859c77354350f4c5dbe81cd2af399743e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `672d38b841a5eddd75f6492ffd7d2428cd47c4417d68e93c01538dbd38bbc07f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9945fa940416e820657ff700b6eeebd6ddace8e995c4d697688d02da70d7e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ecfd912f3ad11e1a29aa562dd953a40d81cded0fdd269dce7a2bfc509125cb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135c0f7375f85647bb8a7ecae2c035a0d23a01d1168ea089922047414bda0d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22c8cad1d5ec27d85244eca54dee4c47cc0299fe158069a78a3977086f455d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd2555db659642a30ee9aa04c747b6ee6f1460ae13fbaeda87a56c39f306d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94244faa5bfbae992e4ed1ff5d93bcaf1b848919dfd1073adf9ff64a4dcf0a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5173444bf1f212c2c8ba3917bbf84118b585374fcd341a43ecbef38f52f51ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e9116797de211748dc39a82945735edae824b9a9b4fd162a246372db4c68a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79f71f8910cd024bb981fabaf33b35c72ae3ae0c630431115e4705a5a1507f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ad0bffb70fb3cf5829eab9911fb8ac125112de61ce61b69300daa6c88d7904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `021d9c65ec75615485b4c89acf9bbb97d6ecb3287ead37fcbc3a2763aa1c61ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4abef9cc8df0c33b9ac72ecd62f367dec4c4d90fe3d9cc8ecce34b100aee447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `779ea00e49d90af119cd4032b52f39afcf4398dd2f658aa0356cd4d45f9c2d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e75af5fc719bed8a360780f548c04e9bbf0f22a1f89bd7841a36a9788eabb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59811936d5b6dac4963126feb1b6052677533be68f92b7f3995ef6f7780500d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9617121fc3722bf6178ee33a8c8d3afef7aa9d808e501251f0a7d37eac4208f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf88ae5b375fba2adb089c7e92c98d2b4f3df36f11352d2ed646b3c2baa2545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2292d96f30f36aacea7d44d482a9e852263d0e1f6c1fdffb24b563a00f1e95a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6decdfdedfd1bbe69f087877a843e615289bfe48b508c90e1443b352940476f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b65f0346d59fe7c9be43c790392202c37184a45ab9f3e7e5429792e78fa109b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6abd691ee8c5f6f5d0ff809de89866f61d8fd49d8f1c217f0f2ead7b5ac9561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c45654164186d829ef8b6959e8192ec26910e5d0340b9abe7444788bc0fa50c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c646d2d164b2e33fac422967ddc41204978568d6fa17fe2a1aa243b8a39a30c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ec72e3cabd35c95feb74e36f29424723bb2deb81892013404a750c447c4190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ba835fbe2c92fc6459f00a0b873cbc59bad3f37cc9bab9ea9bef7454376e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb974801e150e7ff113c142dd1329bae32403076a69ac9a6450f127060e4f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec0191c51f7956533b5efc373b755549ca094574ff10279ac0eead569d42fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7bc81e5dc5bc554e42897804d4d8ea7f160b4a270f7995d937006f03cf7b32c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e773d334dd8a75e1d8a38ebb0a2a55045765940ffb35fa930f3523f60714cc20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2d2e7661e1835abfa93cc676275b6ef9e89bfdc9c1d26522b3964baa3c1b99a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef39f98e479c0d708ac9df7797bb6300854f5d8655b441aeff83e17b5572db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `627f476e12d63a2ab3d283abec152056f535af150acf0518060a9719fbc73654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4457a33d5de8acaa61ca36dc1f4e80539c859a9d405b0ccbd1b438c314d8652c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c192b3094bb8aee80640229a354c30d6ad18aa0bfe772a5d84d8bef043365e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42734955c45b139bc9aeaacce07431f6835dd8d459fcc14ff21256f880aaaf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7d14fa442feae1c855c585b271f0716bfeb19630fd1b8cde0a602008a32620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08500b5f455725a87da77287b055694efc3525d34894f12540374c55f6ccbff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc1aac3921b26167bbf74eb3a8b464db02caff25c616b395d818abc1a6c06fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee39712c2254521140c079d55c39321f43838e7cac75ffef4a47ed0bcc95225b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e644a42f1128cc9ff960085c7aefa691114105bd30f605577ef6f8d1b91375`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1e8510ddf39d3b8741b4a7dc149e16b530289551ecfb977a45549b78657b22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4e5bd5ef79efd2266570ff056980f5ca404e6ff2627b9b5ad92d2a7d08094a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9383ccefccea784d5c555a2df1bf1e8e7742b4cf2a2635c86e73a2bded2d134d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410a777b728258b55030e20498311c3b3cdcae43f34be487115f41d932eab1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7cf16719dce5d911117d1e9133994c9a3c8b9bdcc98a0842ccc49eb4970b9b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188b1fb214da48699613f46e62f6db7be2c159224403d04778747d7077059320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44fa626ec09017903eaae28bdf00b871d289a1bf6ea800de0b6dbc45569eb1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716752eeee9b7409bff17621739281a2bd3160101ad7017bcb619fe507f680f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c1f5df8e1aa1354803191229a46f3a61e0067413e56bfea8ba10aa52a3d905a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b17be65e8a30842daad3e17e32e5c572f80ea15bb45c4bea72cd6bcc60c8d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c1ec17f1217092c5c040fc31f1c45206c78ae4bbda54ac5384672215b52f67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2d33eeb3f23bd772ffa6c4f4006edcf337974846177411a7f0308e26b480dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8803edfbba9f2c6bcfe6ca403e04f71eb534ec40507617251edd61b9ce5ad2c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351caee49ed614279261b41f37dfd7edfbb4606f19f4af061bd1440884fa2d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `779d056c985e3c628e0834210089f3977a7c6b29cebc4f5f41e1598b237f6253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47c403c02ef8838af27b1dbf1003d353b0b30c6c285732498a9cf78160444e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91567b09d6aec8baeb2d737fcb86de685657594824da32078b348218fabdd70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8261a19c142df224d155bbd8e5ab4cf3ebf7b74a6c3467fa67428d8a4c4f73f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd5631c0e03a7610a9e2f8cf9cf03cc506fbc2e2900d43ee16da91672905a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b021c42636f7f0c8b72c275efba5785cce54735701b2400cecc360821ae54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f595de31d9b98ebc11dd477afaed48b158dae4732d3872c5baef4430085fda06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73b963599efb2d62e1d92fd57a52d626aecfef06f4c1d067b8088133f47f5da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4223d93065cc29143e6e80d63c5c4921985e70e747eeae29998bd2c76baa4a7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b805e2951efa72eef4d13bee751d9866d6f8d965b6ab081e06bc88a7af9ac48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9abac98e8b10061c9ff3e992d57e52f84cf54842c1dead29d380a64bb941b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b05580e6a9281468ca9337b3ba15a34a654c4a68e7a98678584fcd5d01f3fa3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c16bd5be1b36c71fb6b0358d2643b7992f402359c8662c86c99b6be736a807a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31e5e497e558d9c6ae90194135a105526e1feab7a177b61c3d05eb656a35b4d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dafd617411969425bcba6a21a3ec7a436a10b1e392412f959a4b9caa1e8e6bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89e60aa9d379a3614ef5bbea84a6ded38faf36698b9498942907c757df5c255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `297c47c7b07e289638ea564b850c952380cd01885e8c332350a1149de67648f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c0b4c81f0434ee39d98e0fde3c7a70d2d8d05b5076187ed3aa90a2682d1721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd96ac1c8079655b2e4a420dd1493f325cb760dfceb1e381e917cfc62ddac473`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `609cc5a5e19fe808e927f7465de30157b6c54b27efb7992a4647f7d2db65bf9e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebd702c244949920100e04a8be6034713d2588c48c59628e31e60491d5f67a9a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21b653039b0d9be1f8a8ae37b71fff172a54aa7b5e3fe9e94711c6392fe8af22`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4286a9ed2a6c3819a9b9e92af701ba9a7d6394648aefb26cff0f8ff67cdd1f7b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20cd06bba1c5755badce268f3c385e130df2d729cfcf82ca45fca228c6f79dc8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2524442b0fc24a182b8b2f3681de66724d2bcc81d42062f7fed6888dd458ee8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81afd70598ade59a25feafce17f20ba1f3f650da2ce97a0b2b2daee284ab423d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13cc4f43f465f0cf6d4886787ee20c7dc8962b2d680b96be025adb5e10c71152`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e75d05a2594f2d19e9b61fd93353f399f7d888e06e460fc65c715f1ebfd0cf9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7155698d0dbfefa06d4d747149e70ec4c3e1dce84a90302af29fce4515a334a9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `292278544822a776c3a33f609063333cf3022267d3fc2649c2128dcb79d991c2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a024e3f534aa91f8db4572523c2e2bd993c8f7ddc87040636c855379d0c24044`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89ba054ea635c9f6bf050c3512623ac58b241e3abfda7073618ca39414548f30`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4007f42d484278391de189605a4a8a87125dab85bf9c7b048e2d14fc1b29e246`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd42fef629cac01a17854a20e5a7eb69630b08c2bf030a1f8fd309022e62630a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8814d9a6a2131cf5c4aa25b5f0c8f594013668f9dfea3a0162f767f76212d194`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e32cb2c84c847dfa3a7989cc0f699da176f0c722de992649114bccc47bb9ec90`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fc43e1421b3c26297236a757a215ac664b4bd6df7ae84fb8bf2d000c18e4039`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8caaac95c7fae939f96c205408c37c4218bd727dad162407d0561d1c18b4cafb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94389506a3b850f08dc9e96a19923d4b3336eae2621a3bed94c83bfeda154178`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea5a01f23109e59770a58c7e19edab7a3c204cc549c4d3aafc5239be2cb3d6ad`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87c9cdacc405c7e50672b842bd9a8efb73aae54257082bb5b5e92f0d9f98454f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69c4a73b689b44e79b390d358511c56ee6d09f3b2831b529655500ad568e0ec1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a79ed943c26ce1c2e71e078f73e727aedf8c37d0e92b8db26cbc913d647d94f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5fbfc6192c1546b6ac7cbc10918afe1beeac4dd45559078ed70db75b1cc33cd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8c3b1985a62d999c24771c12d522efc70548d3f52fc9556b1e578f077e6f270`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a17a47f4f84e1842b558c93444c30201e877937fd23a6a9cfcafc70b423c4c9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff2694315a49037a4c3da8646189b109c646e258df64e3228683266c8254d03c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00fde97e69c225663099a50ded11ebcb35fdcd12adef8ddf63730bb96cf8215c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f872e13847969d6e578730c4085cf1223d392833975c0872164d3f060e2824fd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b352ae6c8c20bd43e47ecbb0ccc1c9c669599bb12b65c45437c6e5e5aeec08`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ac01b4b8b93d236c22fcc1d75898d7d0c3032b4adc4f045f85c3ddf0b085419`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `110cc028e1eb9f6c63e23f33a4ecf51ccc5e937e82731197ee7a1acf0bd7ef8f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `539e41c5c9865388eee6a67acff148e7d8f10cb2f8ad641f33f607dbf353ff4c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34bff1b3f809d7609fcdd1a87f5d1fb7465685bf53b9be161d4df432ec64f5e8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a74d4282d3743aa81cee257df7867b3e0073fd53edffead4bab647fc338b085`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6022a3f11e491b8715dda48ad4bc36872f41b2d55ee3b575b49512ac926dc97d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b43a3c07d216e6776206282ca097755e079456d2d61398a6c2453f67b1a66304`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6bf5a21504c4a2371d7f93ea6f34ab4c3efebe6ad022c027847271798f38215`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e9b6e5cfce9d18a916cb169b203145e13dca4f3b58ad7c38b8209235388ac90`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5731b585f176e7f98dac0c1482bea39e3258fe2d2670e1735c03d8a7aa74834`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3c53913e44997c7581941553fd05963103d4ad5847bdaa8b794584f260dd65d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dea67ce4fe4b335db38471769981983ff5093258a4675cd307c1b4b625919a1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9705a93dcddf750035fef3c67ddddd6df8619f4cfdda87cd74e7cb579ad04e11`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90651927955dbb978abeb2369b5d48092d67da0f5930e63ce0de2b90f4147dc5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cff250e210d50d94b47a6cc6289357b811e72b2c46ec5ef1bc1cc6984a47e1b5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d06dd19e1d8c1a6d634e7b3fd02a75997fd82c2d236e382380ba3df6ed2e5af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3ee1e3dce3a0bfb36eb25c7113f43c1474565831b047fb8bc8f509b1fb19706`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `160207ddcb8a472edc33911859f1ba3976aa65114e6fe4e0f0c18517fb777ca8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86238aca1ee98bd99952cbc00b673cb7b237569358230f8d19b88e4481c26a08`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39c15cc16bf0f4be2e1fc13b9f931cb7217f454f1d7e936e0224388167dce269`.

The assignment exchanges the indexed values without changing the other visible elements or the length. The Lean specification returns the first invalid index or the exchanged list. A second theorem characterizes each output element of the successful case. The differential Go driver observes the slice after a recovered bounds panic, checking that neither write occurred. The review is scoped to visible elements and the recovered bounds failure. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L122-L127) · [Lean model](../../../lean/GoLean/Sort/IntSliceSwap.lean) · [Differential comparison](../../../difftest/sort/intsliceswap/check.go)

Go 1.27.0 and Lean agreed on nine boundary cases and 60,000 samples on darwin/arm64, with 20,000 samples each from seeds 17, 2718 and 65537. Go passed four independent review fixtures. Performing only the first write failed two fixtures. A mutant that wrote before validating both indices changed the slice on the fixture with a valid first index and an out-of-range second index. [Reviewer control](controls/IntSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/IntSlice/main.go
```

## Earlier comparison note

The first model checked the right-hand operands in written order. For a
non-nil empty slice with `i = -1` and `j = 0`, that predicted an index
`[0]` panic with length zero. Go 1.27.0 on darwin/arm64 reported index
`[-1]`, and the slice remained empty. The model now checks the indexed
destinations in order before applying either write.

Run `make build`, then run
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/sort/intsliceswap`
to replay this boundary case with the corrected expectation.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IntSliceSwap.lean) · [Comparison](../../../difftest/sort/intsliceswap/check.go) · [Control](../../../coverage/packages/sort/controls/IntSlice/main.go)

Previous evidence SHA-256 `0d01af77da6d08f591462745efd48c40a1908b889a517857ed4e0933cffd58cd`.

Previous evidence digest `9f623588a1a3d323381722277107b06794e701a6a9dee1fddfee776809a0c95c`.
