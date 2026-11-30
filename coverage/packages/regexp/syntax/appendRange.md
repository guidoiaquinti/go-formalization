# Independent review of `regexp/syntax.appendRange`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. The three-rune bridge fixture can merge either of two pairs. Go and Lean update the last pair.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `3e22862638e0a7c1862b838df05b41a77173bfc02bed557c13c58ad778808c75`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cdb9883091ffd27feeed54222bf76fabbdcfa8c8141b198cab32af1348b49f78`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fc99716ebabff1d3091f75323109580ec86a40b7643223208c518040145f3385`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6af43b3f31f0da3354b66753c25a39db6e75e2c1158b31195b1007469e6985d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d80a4e6a1cebc7f0c9e4b20078d6894f02606dcadc9952bbdeae31a29ff99b4d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `369c02477ec880d17c2f1bf72b40325e2d7a8193131d2686fb32394fec5a835d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `153757e8d91d72e58e012d756c267b28e683211574ff20197a0d4bf77aa0b761`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5626f96f1d8ff59446d8ad0f24ff2fc841d4414268472063c4ad665f8d892b7d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac2e46cc73ca2cbce6dc7904eb4854a25c6b3d12ded28b34e3badda8fabe3004`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `203045d31ec07a98278d85d4a200429e72c073d064b3dc0440644470606676e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa0050650da0d8a46f1d6eb0ad26a14dd5cd5e8af476aca113075d6632da72e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329978e859d95a7b899186d26b19d0e298021b7d28a1a14ed5d96f7550e7eb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5724822ee93ed7b6370c3e7449eaa35cb53d77f85983926153944ac93cfa2fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a32008bdfc269f11694aa053d6642e6d5a7def09902945249570333296bcc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd3028b47ed635fd35ba075c88c5faf1689b7be7e21ae15d11e1c1fad7ff83e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca8108d67d829c0430a2cc7e6f019df87460df5b240e57fd6683aba2d95d14a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa119454c20672aa39ef8a03be78612fb16c65a8339804104dc32ca66bdb56e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `686d90ba4901a6d62f0b83371e6e1921124e309a08f4a5f687039a172145c386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6cadca22d0e6202afb8d05fa28bfe69ac5fda6008ce2ec541cf269e1914417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25bd0c446426903183444181bde04d996a705ce2ed2f160f162d150ddfe382b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf3bb137e63a1f643f158629234bd878996e0bb9c6860aea84e092611d27b08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930ed8a1fd974b77d3fadd50162c75b30e0e520b84fa26823b3ece652382ea6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f371c6e0ee54d8d698b85dc4c2914636596a7b2e3187218152b8b0229a00f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56290c0e168846a158ccb6e9ad8d4fe5e742d998838f3d66d0d0c1cf586f1eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7beeb5e6e0cb85c380a0bc0a9e2a59669b0a0ff96008d5b4fa0508d2d7366476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e2f981c219e4296365c4d80a6a58ff9910de82f9d4b6f4949da1b6bca6449c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0088271fe0b100d3a6d3b9cf1101d49d7d9d131bb8f37c204f5f1f610bc18c9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f816326b2526e76871e288cdc52a3c1197e7f01283adc00c569f2ff8be6cecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d2e077e7dce564c0848506b2ee267223cb6a92027ce3d7fe9a39a464c6a95f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9df0372117894b7bba12feafa21b2a1cc66f5e988ac617fd1767dfcdd68ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc12264ef789c7bea3acccc2a6e3dea0c47ae29ca5b6b956d23783cb633cc8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d117d50016c867283d6d99df00d95d4e2272784a5dac1469e9f2c45dd7f6430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c87179cacfe687392adf12d0dc63902b8ba5c7ce7cfb383a7d8adda5ef4bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8e6675b094510d8b3dee9ab6a3d3270c3d65cd67ef93ee187e79f8ee1479be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0edb87960152da1c2e44bfd694caccb34f9f55f1803fe37ded315bbf8e21f739`.
