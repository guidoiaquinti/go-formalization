# Independent review of `bytes.Buffer.Len`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferLen.lean) · [Comparison](../../../difftest/bytes/buffer-len/check.go)

Evidence SHA-256: `b99d2c45565033d4eec0dfc9d2229fee4389d6cff370723aac51383b50f1c88e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01b80661e32987ffcf92e61112525a10e0526dcd33bf00bf8c4a3231b934f959`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `99fd8ed96afc2469b23871bb778e8c7b88214d70db319067be0a78d774e31a9c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `339330643e920eae11dcb09a2d6b2883adadfef0e837b1e821e0ea3db098814e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c40a6f9f94c424f09e5ac84e589ff4c89e864dfc6f6e790bc139d647fce37338`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c558610e52a12a04e5c6f917b817df9c85a9f3415ccad2086402bd7b82e6aa9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb184ac381ab132f62a7fcb4c604085fd05c023e8743283cf98f6f03942adf1e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `80c15c40456e308586ef80b40acdd069a0453eea7203bcb1c54a11782b29fce9`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a40ab2d569aff8f25114ecbc0810d33f337ec163d7e3f9d0821a3902ba6b0a34`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `d24c133de0902c3df1a9b94923e0776e424b77c02346a9fc0b077e4941658a30`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7eb1bba248d433e5febabc191286c01844f950c173c185fd50b1d16d0d31d975`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `39d2b2e5876df7b6504eb2f700f4509c91a2dc5ee9c2aed310529a4df818f595`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b8a5378de8285be709c6ed9988d0294a0cfb440c3bdb851c926a6a28ae39f415`.

I checked the pinned source, scoped Lean theorem, differential and registered reviewer control against the earlier review. The replay passed 17,161 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The independent fixtures and their mutation assertions passed. Previous digest `8883c3bc2b0558a974c7fc9a861757e98efb072cfc5d3a8f2cfe1ff628adf126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e445980fd830d5ed369f39a3e340a3ee10a75e70e11028084ed0d1e7685017c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `019bef9949b882f4d409a30acbc9e3f2d17b38b2a02dc1a4ccd01c8b0110e0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46ad44900bc934aedbf24950aeb0f019e6d95f1f358901d277178e5aaab3a09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b14aec1a6ae04830f3e8eb39a98ffefcde4722ffe253de702ead1b77dfd39b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3e3e111f588e7a3b254671227ac9d125dac50421bfcfb7bb66f87d0e2a5612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e35ed5edd3a41566e887487a5b5abb648df19f0292e9ea755ea8920807b31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `551b3d20625668c9605793da9986e8245829a90a385d7af1014ea0cc1d3d36c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3feae54b5a60e25c3c8f02581ad6eda38ecfd8833e55dd19d7e9a223a36d5ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093b2b90e4fd462f74a9d9d4d66a66f9de88bf5e27d5b4d20482897d0759c862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de23e6c87853e05d055d585f2337b85c1005dad6ee39c99bd4af86f9cf1ab4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8646b62d2a38fbb139f28a6c8875d717f8f76e846d14ea15bd2c9006d9cc258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb9aa56e19be2008ec3d295a8104b7d5ae234e24f0783418a0b5c5892a93176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bb3be8a942f7225db5b88ed93ff7375d1eaa164369a34c68b8cd24c1cd17b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf50feb9e14c310eb1529b9adedfb4d32168b7cb4eb350cf932f0ac693d45062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `845efc5977fcf75ae8605fe0b876e0f5beb8a3619e56081f0c52faf0b0cdb3cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5efee640715c314d0521cb371cc7efbbf43f75fd5624b7b672a2e0b4e8b1d314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2645d73527d9ba82a2797f069ee276e482effe888762c28a0f1f26cfb6a2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85efe39adada0d82981eb24d6fc2a6ca947fb53c379410a210a378874e3bc9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3175459c6f770cbfcaeac1118608547ccd75e2a11a203dd00b100bdd3bd75e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1d2480a0601aab8a4837e6387ef893f5908aa020c88af61a90db6057c3afdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb87ea339d2fbec5a171fad58d16ae55b39cd4583870d332f42d55a2b475bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a17f5d06477b949874a9bfb7e8dee5e7237bfb5eef2e8b421ceab881d76435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d27ff7403082e152d819950665326fd83d679e6696ce53f8abf194936235dec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab79a02d77d31ed76faa861adea555b78d324ee9d96a0ca995e426d4d80379e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d542d979847c2cb894104bc025a79bb60f7a9db2b5a23d1b4ace5de2031d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908e9d9c1363f3f5231fc475d35cbc4acefde56e6feed81f036918c356894711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c75dff29f72df88526d8f8c776aa48e1a941ba511662ab7c4f39e23becd3063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89aa350a99446d943c337da0f95a4f7eef1b724f232ed591f0700acec5e39c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c1f011de8497bc349c7e8ede2ca2f81b7dd0adbaf60fcca0bc1ac24f7b79c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0282be42180db9747e0b9b9962f425b75538bbf3e29820c867948ccc4b9c18f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393218e310eaad722f6ac206b5c131a41d616932cb98a1f1bd0c76e4da410bc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f795090896d195a0a4c99e04c0a1704ef7dc23df405350075ce7e75904212a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d9a3e6eeeeced79e6800dd89c17df1d6f8608b9866837ec0cfbb57a76a5344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76df02c7d11810aa0053ecea74df84877be8f5088423a72a0b84670d7229ead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2bb73a00ae97d2905f03969f73e3a462bee9de958db7a1a876037214e8c0777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de2347b9b49ccea05b30201a1ed8483d3b33c0514bbe358ca2059b716d57d5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c2b6c1fd114ad4a453c3434d93dc7881af8e2f848c05ddf66d2b217dc007b25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d341644246f10ca7a8da4ff1f56cf72facdfd35b4f81780a64cf1463d2095a14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb19fe50fe4780c926d1c17d015dee7398d4e9342a7023a043561fdd3899899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecf9f4e6ae3d97c067ac8ae08d9f6ec88ebdffd2300bb9f8ba7e23f62dfb381e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741c893889c4f35aedb6c7dfae2a564db753c07a2f4ec85167b7ab5e96d96a7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e105f0cd629cac1a48764d07f5f33f7c7721ca6726059a2a6003568870cd5402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f29da417aafaaa715d7641bdd9d9ebc9bbe04ee5d28b68bcc6d9cdfd15b653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bcd64940bb5893d551e67980ffada5e589b30bcbbc1d1dbb3a4c0a358984566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5601d398480093c017b6896657def4ed9864c230fbb84f776320597575bb389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb726435fb2bacdb762ffe1c13c98f2c07bcdde7f2739057092d3b9c20156bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6456c28699be67c3750cd213bdb72b0a735c6ae16e968b84fc0de87e7a034402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131e3650f75f4fe7b497fd2c074954d7a0245b370260210486b79ba6c1f2471d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bce91bac868dc90dcf0852c0c1827e5a09c165d6cb44b8638cb3aebb0c34f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85933cb10e79edc634ae5158caeb3631b7b32bfdba263e0c8cd6082de305ba06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91a5639b684d532da561674e21ab6ab5bd1d536884aa68d659827968b3e2413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b746de64184970508fe428988aa569b8ca99130bc2b14a16ceb7951f4e0e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ad6026f9d5e8c1f14669e632ba3aed48e6850332e72b1ff6d409b5dfec647f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aadba436540dd33bdafee2eecf2fbd7936d8d1a2553ebe08257023185bc05942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648b697f60af1a4591b1733bc81a4a8d7a31fa0c5dc2fc6cd6c0e8843ac553d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975a617b823a875c2e8506951a831b23de5fed5c46b4aba944a45fa7ebeac085`.

Pinned Go 1.27.0 on darwin/arm64. The source subtracts the read offset from the stored slice length. In reachable states this equals the unread suffix length, with zero when the offset reaches the end. Accessing the buffer fields through a nil receiver panics. Lean states those three results, and its executor accepts geometries whose offsets lie within the stored length.

The direct comparison passed 17,161 boundary cases and 60,000 cases from seeds 17, 2718 and 65537. Its setup uses a history-derived geometry whose subtraction is preserved when Go reclaims or moves backing storage. The independent control ran ten fixed cases against the compiled model and native Go with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/bytes/buffer-len/review`. It recovers the actual stored length from capacity and availability, then derives the offset from the unread slice. The control includes truncation, reset, compaction, reallocation, and the nil receiver. Returning the stored length without subtracting the read offset failed three fixtures, including the buffer containing six bytes after consuming two.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
