# Independent review of `math.archCeil`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/ArchCeil.lean) · [Comparison](../../../difftest/math/arch-ceil/check.go)

Evidence SHA-256: `1fe57011cf0584d14c9faae07990cbc71601f4bf853debf3dd1f8c47cbbca729`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b7f5d733b47c99e574cd6c2c62a32721e49b9752bdcbafb6653fb3b5b0e53cd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1262eb0870a0ce15d8c6b770aaf79d3a98ede9d4c7927e7b5c75a24686a181c9`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `558c3fed00806f51a065ee429871d29cb27173bf00f234952783771e0e756f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e439d0108b9b9d582bf1790241820ca20faf9049ebc43b0978e29d6a889fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72039a073d2c4452eab09deec659fd730fd39deafc5c1f361708369e542ddc69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c86785c7e431fea340c25d4db85e20c28ab975806d5c575e69c9847fb972b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c1e148718321c9d95cf026c135f182ce2ae5d3f01a5e201bc16e0f5a2e1c95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe70156cbda401aa304ab6467fb299553d5ef027344970f1e68b7d203bf9a5ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faee8fd086180408a4e5d1894847208a19b5fcc25d1a890c783bbe7a496d47f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d257a618e727bb598e2a9f0b382714b10c8f874b88d638e58f90fd54c5546b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8544badbbd24688daff221f2bf33988e990796c8b99eb910015027cce91aed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c42ec0ae7d21928a8d407ec10ff7db62e58866aed51b6cbe3b2f685ed61796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac077056ad923c3fd15478c6798da3800ed20d2ef53d09ada1c4d493814e4b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8c8d945236c67e05d11be44c46c6b57c0c37206e648cdd8484af0b5df94850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03219aea33261bca4ab498fcba3fe7d66983c15d6badad4b4d3e830e654fcaac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db125ef982a40ed8eaddb0be342d01e9c0b340342d52615f41e6f166498e4d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2856283095d178d86ca7dc71e579c6283432c26a22fe88cdf0516d68bec4a6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6ee3fde1660ebc5bf1d8b06301fd1653db965429224b2548f3bc9eff3309958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33402660f80812e7dd75c1c9b47b379e1df71d329629c9c5d8d206a1fe6738e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7e5a33bbeb01321ffd849d3eda21a3b437d3cf540232e3458cb6fcbadb1d726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d029dc127984e0033e45a4dc70f2debcb34358d33c3dcea7b5bd39b88b5117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd1680511379d3e413a14b08e17bd16adf321c1133cfa1ca40e52b313a2f8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081cf53d4418224ec5e19a6579eace6da32aa7311e48dd3322a82bbcba1b0ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98ebe86f20d280b42102399d2ad3956650a6cd234cac49c0bcd0a8c03599dd16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80103dcb3b06a433e865285b6eaecc3f05f18107f15a170c149946984755e5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdac17d727c6a7d180cff34b964e854e3f36f337f62d01314d770ee48de214a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a05e6a9187d71181100853fba1f33480324453e8e33276b8dcaadf0bbd3521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f1484366daf2ff54e8957837e46c75e9e580b9756348304f5d07e144a85767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67c1af79cb0c410293d84666d6cfcf4045f8256846837c3a4d4b055924ef1dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54199556993b4c46b705ec2efd8252abe5ba53ac783a38138afff95a287af583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d5fc84029fbee113b4c140033e2defe79f9414b1691f1c268e299617580a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8fa71abc05b8ee3db4ea8dc6fc393849e0704526e718e6fa66f4da4ab0d2c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c9fa2c60fb420ea13081db29507a561b0d02c5a454daf793290f26bf2ec62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80d68b94340647385cb5279baa5383d93a45ff2d49b91f20dbfa08c9b84999b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd593d84a976bf33008dd9964e1f2c0b7df35388db42907d564f2b5a5800b209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81075e259babe16ef6a16b234ce0be62aed2bc90b945599372c4a45db4a7c77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32988b4a89f8155354e9dfcbf4383fdb4c64fb48de97cd292f7c9e358db69341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ad882a820106bf43a6375c8ad4d11add7ce5a537723b2b2d6c7b5af549061f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c65a54efb383d0b34b64dae911e547f7b1d3ccdb89723a26993eef095e9573f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b456653f5af2310b060e2352b10fdd929e346749ab8dc471a52c0e41c2c61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ced8f62bd6ff807b0a1d700199a05439ec6c83f1c44535ba7007f94b6b99a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb157cf0cab5e224db4f1f80fa1c7e0e29f4000121de2f8a06166232619bbfde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ff2db7b7387df3c9d822fb66b1b16d5b9d899c236bd31c6c99896cf5fee5e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc1675443ce649fcc130d303eb546a2acc11a4d3eab5804842ceb07ad7b55a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310d1f9e3357e779eea6735d4995c30a3af0576a149d8a710078f7430a6b7991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa040e2b154d77a8a0ac0ed614c991ad0475613fa4ebc7e57a05cf93646764e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99a1a29cd3c7f8d8ecec08a363c57545d592b8bdfb5cc47f3b6d4612981b617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbc408a05e88924513217d3d89b1edc581291b9bdcd02f6c6ad66aa8d12a625e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b93154942d6445d84616e452e5e3c023a436b9a1424eb41a2426a1ab7f84266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d043d4a576337e7ff6892ae1553cdc1b12861568b9e2b59c279d21319f4a2dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d566e545302e1cd0711931d0f1c6a6bbefadfe38b2faf5afdbc9d6b09bf27e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a5e26e7735f386ac2bc84dd10973f47c9ec364dafe3b021e2d23efbc758efdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff45bbbc6e6441f304787d722d042d3966e0ebb06f800f9e25b18e00f395d339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d46a1c95bf3fee69505245983e222462103ae1e162f9c261fb1cafcf480cd8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cde1d4c3fe2c608896d560f38baf488d9dbc4861ad4c737b479bbff94572f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32456e8f667d91d292fe47eccbe3ef1b7e5d99e772072d77d5c0612c668a4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a358fb3516f02b3dbcccf23b7a0f4391c344c37f2c8a1da6c4fe2806c43de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a42996e787ddcd99351ffaf45f7c365d2241d4fab0aca492fd72778ed5afe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d89aeffaaa20b47e1a09b2e7216e71b17a5d7d4493653008d1f1235bca759f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7feb6d8037497298a155012472a652a4055eaa23bd52a75aebf4a3650650b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49eb67abaf2f99bbe5838ce90ae6b80085fc9f70750c290e71282944610f369a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b83873ced7e5ba2fc56d3e47533c7e89234dbdc09c1d820a1afb322eb2b603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7656198437ca4e7d62a5894151091514c6736f03ba045a7f881d91ce4b1ba1cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44bcd55db6054a709a3b5549c7ce2acdf47bd9ca66d5ca018c6f1b17253ef3ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `523fd6c99a4429980f18e09422dabed8fa6b90b2a17e65eddfb42d8adaf2a50d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `234975ff27939c89e7ca89c2d3d849abdce258c41f8849bb61d9f11c01fa8d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9980984ab8b0a69bfd5ea63da6cd03754f76f83bbe473360a5fb7a24e9d0cf34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874d836f3582183ec04e8cdf36a5ce0023bfac4838e6c7b6313b518a27ae4b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e73dc6ab943da1a2f0deda5acc91e124c5a127ebb970e48a9c38ccc416a87163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dcfa40f069c8ad7e1149b8b2ccc1a54c731604d9a87cb5a24a18fbd43f3d20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96889ba1e328e13a7ea317588d3eea30515e8d417dcc358a1867e926815150ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56be1c7d8ce7b984e6c1196b192aa0a8bba7552ea886a80cb2d2da19d6c1c243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb27cf93f64a2a3d6d663247c83369b3606333a85ea40aabe4a5116f3e61de3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc0cd2e333b4b70529f618f127302e4ac03be1667f30566a3643c35bc39a420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d992b3f6d68248e9f907434dcc34e2f9d9b821ba456226aca13a0f8dedab03ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187271868b94dbd622c33471d8d80866d71431ba083e174d790ce0556b19e923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff3de39afe3fae0bb21ffa305e643629a6effd8bb4dbebdd6ad44a2f29048e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a73ebed6bf37570679e5b1e41b89037ad098ab8c9ba7c8e3fa35901106e0d12`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76adc748192244632dac91be346c6c0a4b0c27ac8d96ea0176c67d3c12f3c0a0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4795b82439f8a621fa3ea1893c255c8b75ef7e2d05b5e9805a4be3850bcb2633`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cbc9eb71b32d69908f297caf4858363ee9f585af9725ea1db81b0a50aed341a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `343fbd79f6c753c700a32951fff95db3df07871e91be32d8207c57bd68408799`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc7dd4b1037384c1c623f6425ec63a09506101f567d227c17516256fce445496`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77d544379e3468826159e2bf5b0ffbdc9ee188dcbd7da93e0e181398c8748e10`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `808954f7919a2795cc7efec3e02f262aa7ae8597d8676438ae7bf58951e75488`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cda1f06bacac7d03599cf07254ff23037ff6478037a3782f0d6b58fdda1f73e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67838d56adbd20070ff5519ae8f099c6aaf6a28e872d264e8ef079bdc334036b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `178e564698b116ee5ec1de45bf3fd8bbdfb80cf93d30ef252ce3585a4110cba5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9658ca3b4cc1139111efd3fc0fdab27a3e4b49a96de276fe128b3f1f3c618f1b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c98b65ba3296a448f535b05d02ab14826cb5991c24fcdee7f17831e9767d808`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7663d3ce0d2e362314bcf882e720e7ee81a27393bf40dbd0a82aaf4a6639fa03`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `708cb8beb69322d9c3c5af7d2f90bf0cc4898b842357b7d6dd2d1d42c0941938`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83e523d95ffec4c097f88a6178f9294377606d24f072f1195bbddc2b51c91392`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ef1b3984c53a6691551fa5fc9849835fb324a9180ef41ace708f2908fe96c77`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0345dbe85a29d312bda59962dc4b072f09e48ca051304801158ca81e6735e09b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc7f84f6a97c51420ed4f49c972032e6b112447ab9acd6da3be7262e5b7391db`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d73d47f6382113ba773f2fe7cdcd97c831ace690cf397bac68413b3a0c51796`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7b5e419dd9018e4c78f396702155e22e74001fb227c5b70017e9d0c5c6cdf66`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `264d327b03ff0de799f25ba88f40318963c811d7494ef749a54ca89d714c1da0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5993343cc13fdc33b58a09bda7865a12173159d35e7cf2653793ee886b3077d6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `416def7ca5e6ef7f823b75f979893eadaa578aeb1e34f991ed99fea3285c7cd6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ffe2613ace9943905bc47de0d634e6f3e229c089218a136a95d6cbcf9b1eac4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd35ba9c41d106ee9919db15a733d0de92dd35b1d181a71d5b7dead1e2c1ba2e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8ff4f44eea3ef027756a8c45483ce59e894a0669ee88456df3f2d3f44b8e89d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40dd92503943aca3691ccae198ed298c2c0e5503477a29670a324f66cee8bbde`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03e33c6ae90fd7e8456b99a0f504a09289313ef19717e2ca79acfb984496bbd9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f2655d03b44a3df9ae843aae6b71493c380937d0447e478efc69155ec9d6d9b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d8985b191c53464a4016bc63a24aac00ec7d18bfb9ae483103cf0f8eb85c339`.

Go 1.27.0 uses FRINTPD on arm64 to round toward positive infinity. The amd64 magnitude guard returns unchanged words at or above 2^52, including infinities and NaNs. Below that threshold the integer conversion truncates toward zero. The comparison and mask add one only when the original value exceeds its truncation. Restoring the input sign to both zero operands preserves negative zero. The Lean exponent formula agrees with these operations, including carries into the next binary64 exponent. This review observes the NaN class and abstracts payloads and exception flags.

I ran `go run difftest/math/arch-ceil/check.go` with Go 1.27.0 on darwin/arm64. The overlay calls the private assembly symbol through a test-only bridge. Go and Lean agreed with the exact rational oracle on 94 boundaries and 60,000 sampled words using seeds 17, 2718, and 65537. The native run exercised arm64. I inspected the amd64 source and ran its Lean profile on the independent fixture set.

I ran `go run difftest/math/arch-ceil/review/main.go`. Native Go and both Lean profiles matched all 16 fixtures. Replacing the ceiling with truncation failed four cases, including 3.25, where the result must be 4. The mutant that loses the sign of rounded zero failed three cases, including -0.75, where the result must be negative zero.
