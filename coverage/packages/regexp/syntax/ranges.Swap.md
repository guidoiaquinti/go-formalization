# Independent review of `regexp/syntax.ranges.Swap`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The control checks both pairs after a swap and confirms the spare pair remains unchanged.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `18dd5ef74eb559efe89916a93dc3a81b29d7c30a76e6a6c979327b848cfc4ced`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b58aa50445517b467f6d263734e31ea70e974c8f87a2b19aa09b86f3dd996e1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1ac0d6fcb497deb89c5ef0683ff1a8398b2810e82f475f6ee5a11e06c72a4a1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b75bfe1d302ebdb6c64b2603da8283b8a554c0439b2da76ef477e3868bed93ac`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ea100b71791952e37e4d7c5082cd205e836c0002f02f985d0d1c4fb420e308e2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6d7b840738f18ed888aa373d7467587670f557511400cbd2772f232fbe8ab37a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c157d5aa58b7152ae375bb34f51754b4b6fd839d9e6cb6ef08232ae04e15a93`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b316e309e04685bf1617bbff2c2d27df2d14c50d3dbeb9c0c3a39ec9cbf295c1`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `37300d943e9276f4155a8eaf9faa4c39e97b9378ae36671b63fe9f3498b534f4`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `716ee50d73c96029d09792327f6c028bd9c833f0ce7ecb8f1df2404cb188ee0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6380b3c75d2ddcfc62b67d0719886919cef60d1ab8029b34c8b89b9ce37c693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe7c350e24cdca44ff75eb37356a4e754cfe3289eab0ba6cb4ecd7aefc59104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955aad5ca6b34eca63f7c517c84885e9f3385842331d851a01facab97e77540e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c0628a02bf26bd6351ab955f5b811e47e43110a3d20ca9f8f14a642b3c9ad20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5438473fa11263d50ce353e15df9ef62fd8e3f97cbfdfb8ed93c8b0dd87769d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28f92c059838a5aad2ba0641d97bf2febbc8c57400f6af450f9b993552562c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265a529c79c0e33719ea405b5a72ab5de0d4fd0398943b501ae6b138e4333020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5be011a439c840f05ff56db8bcb6e8eb576be26363afa29bc3205c5008aa5568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43db20f2557aaba833e62a2727872a2e0fb967c906a8e156e1312fe6ce6ce7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b4e57afe70ae58844fad55fd01109f57f7e811481c954cf564635d85bbe344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71bfd9465b6e3f517680639bc76178943e8747e9c76644dfd8b5b284334a45d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30b77a7d2369c9da00b8e0f47c5b52a0ace5c674f6c6b781f3e2fbae12cc2f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ab7897f763c230f1150ef09e42ca3dc4800dbd7decc273f7339f8b15e898dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f91f27f8ab41f4856e6b1672a7958c96ddfb9b4101c6bb679f2d64130e72db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263d6dff5a09acc82d9b859ddde869c6adf0c7f177dfd61816bfbb56717bc53c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99c3f48db97fc537efae8ee7d2993c1f55042899d3ab834f8fefe75c227df45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc34a9a962c64f65e8646840ae762b45c45e0bdff15f36792179564192b2e083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3573bb0a7a64de8263c44243e3f78be0eb71edb65e342ddffe89f09685f0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a2008e75b44bbefe44c13f3f83dde44691616ebefece49ba8616d5cef5479e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eefe09335c1fd7ab268c193921cf92b1071febc14c2f15d3f2a496ecaf9e1c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8626f8a1833999f99e77180df0af0e0d52f03278a88aff82da84d8f43cb533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce7ba71ee93de979665d318d8f0ca0c7067895123a12a16f0f3b999cb2d833cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5b769c36dc6a9f71a21af6e2c1c276e55bc9f3beb5b3fd1ba763518dd1fad4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e535836b7f745b4267ed0809f39636e146933359a1fb35532bb84a6ed29b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe59d3c0bdec422a6cc35e87869b811f205ca2ee3a04fe4e006209f976d575f`.
