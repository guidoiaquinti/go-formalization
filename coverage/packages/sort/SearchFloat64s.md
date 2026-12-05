# Independent review of `sort.SearchFloat64s`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `bac99de033bbc8e9bfde379cfe15e508a572dd651e88003c609874f491552d5e`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SearchFloat64s.lean) · [Comparison](../../../difftest/sort/search-float64s/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ac59cea5ea0141a3ac31f4a0385acc79c304aecb28486789a62fa9e29d049c5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `26979c998a32ebc1f7a74842f3ed0d4226564acbe244299a310891bbb582b8f0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `400e4665ff102f425e79b96cfd2d057e941b36bf2c25bb4c0c4dc4ad5138207b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d12956bab9ae45354200c3eb578bd4079c664fd5bcb1d3ad3a50fedc69edbd8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4544107e0783cb06ca1063c1ac893351fafec9fceee3d3c2cab9dbcc609f12df`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d3fcbfe4fa3a27c282666631f60e3e3dd590d67b1c7351e081664a85930baf1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cd345a9d1897ae80d2281bb69fa5cad180c959ea54cdf8c1fd259a4c3822e4e2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `28ad8aafa817cb653e25caa128db396a14a28374b02bc80a14d5fc548f0c8523`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `62a190f381c473230365864c52f73df930677c32598b1b43818667e07680e235`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `318e851b20021c2f6a2dc35d812c12ea8c38b89ce5414dcaab9a90e3c8a138cb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c78a07823be6bbc0293f4967493d6e63ac3bf0199fd1fdbf2934021dee62a7f9`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `70f3df7cfc1cbc92c60f38ad1690ae926dc2cf66843bdda4a478f1671aff8e1d`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9e59266c8ef2f41d8d6d2f09c9db872a8df303df39639e55514e119afa92a269`.

The source wrapper uses ordinary binary64 greater-or-equal, so the recorded partition is for that predicate rather than a NaN-first comparator. The control rejects a strict comparison and NaN-first substitution.

Pinned Go 1.27.0 and Lean matched the independent oracle on 10 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed six cases for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ce8e949065db7f3ce5c9ce5f08caae31c2e167ed33ae8c15c4231ee8eb921e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104f31d33b798f5ab7d62c7b7c66838aac6daa780fe0e3c596041bb959cfa5e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c64c4029a12150d39d9950a563229bace9cd972b413563cc7e01b34325b2afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7617f3a55c212325b1c63232b31f9129e619f23a5944916e102977fb462c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bce5d3408c216df9f5fb209ca9fd4cebb31bc7966170729bebc9a2f2ec6559c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399bdc5b719314e3eec60a2483955722247917fc8f4b9f4ccf1c684b256d4ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48e75ce55fd5a6a105294f99a1b2c6fc29dfe00f4fd841c39b3277bc7f8a351a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a468310f3c06220c3159a3bd6136b70e0049fc0f73c526ea8cadd8151b6190e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d356fe06891ec4a486291f0f32ad639df772f046f27eb8448ff40b7ae2008f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23050d425fd6733ee223ee76dc5ac77b34bbf3ea9c4bafd8b6f070f852664a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef3fc9628d8ac09042b3e2d461532e9b5dba3801e051c395407208abb4a1ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `810ac227a36d745bc74d286084e69ff29860b90907574380729ea8ba04e2c85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01fc47492f1e7d44b181d983eca0a9c8b3629a709cdb2a08208971ed8a25ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7563faebbd185c278b1569922429c1bc90c5c139aeda2782260768b67f4113d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6976b0063e87c2acf8bbc422482203da59ad26fbd9983f691d09ea854e9e4aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72d00e59339a71ffc3b7e8db4988b50aa547845cd687c79d6e7a9f05130e125e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fccdfce74b7552441c86419851bbb348bc94427b0407ccb7c0ab23989926315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2574f3066952068698a175513d5eee83a02ec379c2e880b64af4bc6eab857ded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07305d9aeae9faba75f42a93b771d9e36fc5991e31ba91604484e2faac256cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29d18aaa3f06b67e835f88d5003b705189859942f87572a4a31520481b8bf53b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67305bac41de5d1f64bf210cea14467b130b29876bed0abd601a815d3037aa2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be711c84e82ef70a2f452788a61f99bc26d928e0c4142a424ecf6c6ef8c7ea93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb44637722e5713586f613b0e80ea0c325caee54de6c3484ad0e6738ffa8147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e90e274b8300d2e47a55dcaea0e94b4803c7d86f8a3e8064c0e6f6bdb04910e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ad20168c8b9039bdfdab22a943ce25425642cc9f734a48d5318a435f8f8940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7950cbf9bf1923435f429828f7e1f9fe8ed284b44253345f0dfa7898565ecf68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d0cdf22bd8117fa839970e6ae8f23308f131a5198a5e4601050219020abb9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32540a81727b28825e217c517aa59861d1f1b40b59c8da964a781305caa0af33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b8f0f4182f9154419c7d86e51d0b8025ed1cbd51d1e63fadc4601feec3947e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce71923c36325af9e62e28f247e8161440a843f10eb1a45ff0ac48ec1e0d71c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ded9adf06535db13e6a61246499166d4c555c9e7fd7837af834c8fb0998b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15dcd65cb2c91c05a30267a3ecfbbca44621575d8d7018c564c143c32a2db8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e5c8b83d3723fd53a86b159e2672fcac264e253a0ff65ddbdabe99de7b570b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a008eb15338bb75b6dd22ed18444c76337067c51b7fe41f76cca9ce548fe82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa628d45db17289c6af9c4969946fbeb6e3850585821a08816fa09117f1ca0cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e088918c4fd80395e90b93be65f4aa83782fd3064d771926218f06216f1f26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fda45e6536525729d9ff56b52ed608d2cf078ce96c9857a4b02860a7943d8414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc15c85bb1d5078aba8267218d20fd43d8f3873c9a6051bce8be8292a915afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d720a24da7db2c4982fa80ad33302082964c12fa9111aa549f3f54d29c739cc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214ef88791c785119d2ddd92c9c8298c0584c598309a9db445fbd4b35ae7623b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `717406d124d6b93a9856737489acb2428e079c850e57d3f154622e3313c26f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ca58d639ba8164f5c295903383f5cfd5e8f0b822fad57087226fb645d3b839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b987b1ee01476ca71053a1dd6199210c2f060bce95a6dd2fa80b49ea22b99cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf5b1247b8fd5f593c5e9812baf583e27c2da9d60e139cd079b7425e02f298e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e944aa78e846705eab2f1b9c43c2b7e6fc6224d29cdff297263e74843ac04ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4862812f1dbb83fef86aa4a07b5f8a1b8e056866b613753a71e2fbd86fc7bb5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af375ac9fbad4e52de08c329abffae0d86838511b9d493e9d8435761af5d338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4cdd899b9d65e5374fa9da8d5e4900eccb400308a8907e99d9c658cd1be7895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cae7fa8f579be8b73809365bffdb9f4c43b25d6629fd736cfcfe563794107bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e8959ceb4ede86a1daa44d40784ca5e6275fd60bba86cc5c0f7e76aaeb3cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b89c219d9c94a79302b58549364fe467eca330a4dd5219673542bfbb756a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cea851717c2dbf81b231afb18a88cfa8b58970610dace309929fb83439fb65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c1104019a6640740ead549933c8b2fb7306eb8d531d0f36fbb408172894ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ecd6ce64176b2345ee9f87c77de5ecd484df8cdeb433e46b10e02581dbdc1ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20acce6dce64b2cd192434b4b4632153b86882988b3214102c7d6591b1d65ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0e30c6f39938aef0b3f25dcc28fd55062d4503a1494316af081288d83d1da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7661599c78166d4f34f23c83d06f6c59ed4a6230ddc0a808808f935651fe0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `004d7870169b6d00146adfea4d065641f99f6769a711ffa98e1ba7b175919ec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52991a2155a53cd14edc83197802f2ccc92a71f57460d8bbea8c8deee5d31c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5eda32e6f1dd53e12a8d835b5131821bad396a1fd32a6c84809b966c8006480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb282af7fc145c46f8f5e911330c5940849e0b7a68b392ba87230edb1d7e0eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a268824934e858ceb37cc89719eca57592db97bd0ff7e8f7585207ead7c46c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63803fbe5fe29dc5a52c44b423f0d838c3ad850e6af5aedbc1b0ff67c7009cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `174d8c921fa95c26f17dc5dc13a977860689afd4f8661c0a1d27e5c9d5da7650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfec05364464093f59f3b32ba61bd5d2015caa7a8445ccd64ed922f19394a0b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0067ba894bccf8ef776c13f78f79c0d976de8a409e3bebb13b16b912f35637f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfe42e2ae476a16e98e95b332b4ded5ae4ee5a954e9aac4f6a7c62fa559dd12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d15153d6d89a5bd5cf35b585f32e5a67f2dfbadb9ac82702425369fb25934b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e531ba10c5262e3a90693f9f8440ebddcb4fa390c2e3a2cc955c863c6d70438c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d7eae063fc0b7bc86d0e1f7eaf58b2a9380b1c8b50235caa51c591716fcc55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c656888cb40390ca380db0539705fe9d73eceacdb41fff295c535ed00671a3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe0b1204cb33b8d319a54e76d9198f5a8ee15791dd1cde2c4fbc3c518a32b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb0a9874c537fd5658c00abed2405018c34ae0e31241d385db77a529f18b780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b876c2b9d384a474fa45893a64a45bad7f3f1a4fd954d2af5bf489dbafc37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `290e0edc5abd6a26c30f8812c03271aa0bbf995a7f128e72029649974f83e658`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9aab10cb8e69d974813c66a1c4494fb019cba7b8459aacf172e683a1374fa624`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd48d147be764ecf7d1741820f46809b0b6938c77372b8f81ef37155c1568495`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8e25cca29ca6e9064a6aa83ec30fe8d5d1a14a387c38f99ea8446370406cf8b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8219822bbe05fbc6bcaa92fbaf2f8cecff26e1e1403441fba1064b95dc3dd016`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29261946ff6f77dc4afc9d8b86847580b7d3d32b2e031e6df520b5f9af9a28a6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e39216acf2a557320d2e10372d583459ec06caf24cee2d3d081bccdebecf61e0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09e91189ea302c22662d64bf441829f4483a36a87ab0a0335df1a622529effd8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0d51b1349b42ab488b30de03bea4796bd64e042000273d14eec2fb6e4de1ec7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b23f4714078a74aec6be061e38e8111b2de2e2749dd392d4778524f472cdd013`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e64307be1eacc9ef34a3890dbf8d3d879e3052803886fe9f7a8a3390a887c897`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `170bb13fd387ed209ea6f5319848d458fb56c0857a3d58973544e8d8d3056cc5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4e55707d7fd30e8796e973305532d6e749818238b2fd3e4c418c0b7bd7f4907`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4e96984c82a8a473f8b9304b03a0d0b64ad6961cd999774f9556b83cc6ea2f4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `022fada3d333c9f3987fdcaf69dac5ddb3448bef1e09dfe204f2119d71b4980a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f168ef7b1bd611d44e9087bf73fee7c373419888a434a02c3ea58f5797671a47`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f395446c928ef645bfb25b878a0bb57c1508a4ac46063afbf9b319a5537eff6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cdfadf331657d56d46ed1162ac6bd826f297fb1f5124a4080a1035fc1fcfb0d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2897383039cd46402d907c003f20a250b53089af1d2aa043a9f318031da7d31f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55f2496ad8100575beb79873ee7235a5246823df7342e5f543131d0ac98c42db`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50716fb9792876d50a5755c592f2602f7133c2ea74ece6a4bd1e4e0a4344d85f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1dfea9491db118a79ae389023affc178d1ccd0401196c0f5687ad87aeaa02aa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `254d8a026b0fd6e493c7d396aacede1034df145962e967b8ec1a713cf4d6becd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72a611934240e1d09110aa6c159733a036ed200f168519c682c669c9f8e1b892`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1caab27f9fe847d061ef5ad5744299185050e3217da71a68bd19775ec251218e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `836cbc36c66041297422125e19491303502afcdcd197ea52602036fa991078fa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec5c45aa3af22d0a855ef96bd5af7aa63c91482e9daafd63811d7e84f24178f1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91846a582a65e645a1027698f4eef98e1082ff35efacd95adac5ce22d6efb5c8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dba24af69bf9b153d222b8a6c6d0f698fb089e807506b602dea93ee76aadfaec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcdc8b7a54433365cc16d86cda8eac3512e6182b641a2cfe8468676dd4079e65`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32cc3eee77732af15e9452bfde713557d35897546bfa66845c253dc29875c856`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbf8ae2881b92b8ff218b565aa35025c0963d5a9a0c065ca40d1ae4edcf35ae4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfc5e3fd28f2077d8b7348f2d050be778c2208d7de2c709c6eaa63e8fdd291bd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75233e096a0fd2a8fc246af750aaaa7512f38500570b6695b0db803f824c06f3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e82a317ad30cbd13cc6829b9e1c8a32336fd080b8fe1dca984601293b65318c5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7ea645b7aa9a018077dfe07b3d84dcd58c6684552fcb2472935c7908acdbd3c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89a6d9198a39ef5b3105fda039ea8681ce8e5e274d818613fb8b274623f2edef`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87cf5107ec82afd64cb60ece20e6b2b21c606a90ea33227f4335b8891e2a054d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `320dd19b93c9387da57b735ab7f96e03def953869d849cf0b11a36089644e712`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `697777fb6b8ed193ff9ff1fd695f32b06b0bafab883f645a74fe30a9bad8b45d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99f3e5e41db9b5d6397e3803bb9aa7f121be4016b1e34da8491fb023be6c3585`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70bb87c1612a9add39ea1a772981fac067350bfc813daa2644047363a0f8d1bb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f11033c52addf38fa7a1edb0bcd3640c7f5585b068075734260ee60b875418f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a2bac748e3d669c541234bf0dbc124a4ed771e5cb6c17706e1c0dd3e1fb0e79`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f6be2d3bcd58e9ec466689fdde0d69e006b95442692940efa884273b802609e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd4a22e4e39448fd528f5b8310cf41f461628e34f0ac61502744d8f93bad4c5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4b05a251afa97c16e6906db63ecfe37588116b84e7cc7b570b31830fbd0a05f`.

The pinned wrapper uses ordinary binary64 greater-than-or-equal. For an ascending slice with NaNs first, a numeric key has a false prefix and true suffix. A NaN key gives a false predicate everywhere and returns the slice length. A NaN element never qualifies, while either signed zero qualifies for a zero key. The Lean model uses Float comparisons and proves the lower bound under the partition hypothesis. Cross-runtime comparison semantics are tested on binary64 inputs. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L58-L73) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L127-L133) · [Lean model](../../../lean/GoLean/Sort/SearchFloat64s.lean)

Go 1.27.0 and Lean agreed with a linear scan on ten boundaries and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. Go passed all six independent fixtures. Strict greater-than failed four cases, including the zero-key and infinity-key fixtures. Using NaN-first sort order as the search predicate failed the nonempty NaN-key case, which must return the length. [Differential comparison](../../../difftest/sort/search-float64s/check.go) · [Reviewer control](controls/Search/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Search/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 10 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/SearchFloat64s.lean) · [Comparison](../../../difftest/sort/search-float64s/check.go) · [Control](../../../coverage/packages/sort/controls/Search/main.go)

Previous evidence SHA-256 `dab9c32d2ed5e686165687f3e65218c26c4e2d6d6b51903a25ef4fba48a0e828`.

Previous evidence digest `3e878affd7af428fb3c92a0dab3c83676aec3de6c93057b0ea4087f94f998930`.
