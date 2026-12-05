# Independent review of `bytes.TrimFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/TrimFunc.lean) · [Comparison](../../../difftest/bytes/trim-func/check.go)

Evidence SHA-256: `912290d45c40cb64270c4644a014530d3d584711e2145b1f6d0230bc4348c2f8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c6545f0e9ff28949ab75f9a81c6d3e22fea9fb86726e930401e893d04495a82`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f02ca6cd864236e60714aa388aee0448a9099154326198d6365174ab400ae92b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7fac626a898f2af163f1496e2da839f01e75c5e2d2ec6d9a57e25455dff32112`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4097fc999937a714dcb5ba96ace05c23e52690d4f21a64b051bb6b77f429af95`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b39ee743fd97b640adf8773b0e72475246bbdae6aae89276d5babc46a204c7d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c6531459df43c0fe9f56dcf71b44c69924f6c3074bc9c860cd06328821a04d2`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d1ab2297c004e1f10ec312740b953a2b97164feff93d582613a7ed5d7918ca0f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0281692ef91f7e3d8479e844253dd0e5298deba2824e459d475b77e81c78d52d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `8062277aed5163fa3e2714edc32ccb9476541afcc80f481864c95fe8ee48729c`.

I independently replayed 3,132 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The isolated model and check match the integrated files, and the registered control passed its distinguishing fixtures. Previous digest `d9963c80084b4082689f351231a4d6ffcc2a99c395ee23cd7dcc148be294b84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f134e8e99c1eabe88d27f0f940d4a4ce59021ab4d8979946def8ff185b35b657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53fe815c2689f69a13119c04e40b682f66dc4ca4623ffd9e95c02c6097d2d198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db40010bed6c5565d944ed6ab2b04e495e0a2907ca1582ab50ec92e1f0fd26b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa32947634a8b901b6a2a77608c61bb2ada6b209316c444f17e76ad48619a17d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71750918c488f44b4eb48de57b0e13d872badc7d053ce964b21400551dee3f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3941074e11193d36884eaa027ca2351073dbf15a6beea1d27a759764bbb59d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c87a75a0924b70aa942c4b7559b431cedc326ca63ea23ce3b0902c87d303181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32e753cbad332be7c87c8ce6830cae1d0f972f9764ce351145c2827ffcdc1ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc64b2543062bb7ba25c5601a126eb2126add191388923a53e0fbcbda4f75e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6d435438beca70394cc2b88182857be6d381a625e7b66cc3a6864e1889f381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8db977ce9d819480af228bdcf526f630950c5b0503fe02c5d81523e64bf794d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476c5a2e77e18ce10872040dc73fffcbaf5ff0752931ba304a80b81ff54f7bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cebc54fa088abd7e475d5075b298f6ec546965d464ee40843e4f1fbb9595992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a677513ef3dd7c0f41bf27e19584257a8328f05b8a2da3074fe413809c3ed2f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca63594877d5ee19afdb86c1349be3043674371e317a548113d918a3796b9ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31ab821fd8529bffc6289ba3ab8a9fb9a8730afb9effc910eebd3373b04f5d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf53df98683bf988bb0c747c44435982a2e63e555e4d69b2987fb38736bc67b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022f99aefc95f5933d93be1cf3a6155944813d9d2557b2cf59428487ba33da33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d1cf8c8479f46b3a610527a9ff565328cfc287479a1c35f467ab8a9c1bfae53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8cf332bb172bc4b39ab36e34e8d71bce5d9d240673d74200e289e38ce38bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87f7530954efcb1a50f5a188942781b08c1f67ce513321cc62218950535c5dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276315101733bd39b383318456886d495a6ff5a9efca2bb9103084970678e419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5789673a45051b05088051f58647923a7dcbb889b97714b4f80bb1d0e5ebcef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d851ca6986d0f858c8691ee6c62803a726ac3544a8df1399a0207a557505b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9746772b7c509d6ad5ce7af6a525e008a833a6491ae09885ed2ad0b87e88bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb655a7f81b395ed19d2eef670f1d64b9794c215a5279157791de41f99bb1dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c693e2ee022b636bb0dd44f5a7240db34ff8c655f3419a20a62badab9df579a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0443eb03518a9a2c5b84eac1d9c0573341293204c1e54de79115e8697a64e755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6823580985fb9b3b19fc1ddf5949009458486247c1f380b3bc7fdd4aac388535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355754cdff47f6981d351b119ad9f460c0c94c48d746d6aefda14318dbcbdbe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98270a920155812407142ce6133252ec432fcc804cbdc2786236f533845df8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd2ec73d470da7a3cd62ad656cba08b47880e89448a640b71242c63a84534b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc58f0db57e33ef30835a338e5b050f5bf4a4b3c1c564ba637affc4c986361c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d046ebb17ca4a39447f9d19603ec304189fa938b1f6cb64d0e1e68b29b0bd31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8af742a65b422cf8af8d8825d7005d742f55b4f8659d9ea55d3a055a6051f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56068c206449df8bb3e58a5a46541769ce479d91d157c3c945bad6a0b5cd92a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2421f2e5e2ebd8ff77e0ad8ff65462fad75183352abcde6b26db1fc14988a9fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6add00ee94d90a87d8cbadf34e54aa6094f170daa4a59e55e900e76192626bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db2052233bbb6a8ae790ced0fea06ebec9ed823f8c1db563dcb9f2c473f8903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1002a57a672ad5b02cdfe206453e74501f4cc91190a3fda41bcba7580f584123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f471ee7df186ed7d04a5152f7a9dd8a0b6ec154d694345ecf6996d86efad0765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a877b1fe522903dd7a96f35117928599c0f64c250a8360c67d4e4d8f352d7fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e117bae84998a8160dce5b47768454d6f567d601cc4d98d90b8564fd8b21e898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fae1c6c26e18c7005bb70b91f91226eee6ca8432a41feb2666f251784fe8455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1299c805e987fcdefcd4f420f962a0b797cdf6085f917f6c3f8b6516de7cc6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6430b0732577cb70e092eeb0d67df09ef8bf446f82c06d995d578eb47f43cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a0b90535b0964e3b90ba046e6165e15924929d3c5ecd56fe40f1fe7198be94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b92a9dbb37c515b73580b6c4bceb47a0d492c391013ffd63e5a65f1195c9071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1260444ed97f81bb4b0d8363989ea2c342ad9cf8fb5ba5ef038f45578acbbde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302456133e087e12fcf0eba0145e1cae10034aa426efdb4009981248b364aa2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee815cd725c69029e68f93ada8fbaa39493be8e83f85916732b6c25c4b2fc846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5404f8171ad7ad569c854802db0f7b540a6dfe3bf323e6839ea404e81c13cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1395d56b5e3a39dbbd4cf1115b2442fe1c8da215fac12ff3b932f123e96215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ecfaefec0150f798bff9db35df8402d08e154089ecfca0042fbe8631b482986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a4027125cfca5ea40898831b376d97d20dbf6692c819d2a7ba249c9d1fa083f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76426bed8a8a1badb8a7056962e21d77b220d787803016c0b134b4645062e40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee25450ae519411dff744906d8f94aaa955db385546c8ce7eb8fd623669c6539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6acaff6cfe08717b4c2e0423e4e5c5aa0223f8d7c036df5239f55d42c6b8ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3453573e3bf9bb925f2760148bcf65c672077fe38cd4550fb953f7c96e3b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea5933686aa601ea737b748f5f7b1cfb966f927c0543020140b825ccd47653e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26b49900be777540a9189d9b9f4cc0d7360002fd189a96db35476b031144631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff1952690bef9b587855bf03a6afc2f3c858a728bfe674e1bc0494e664e8e5eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1cb89e194a949b66acd0c0a776965abbfb1f4a0d367a055ad42f1a1d0fb9f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c44a6f43cb73f50887ddc4645ad7310f3bae04cee95816bb52f726a9d91ecc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126f6d3d3bdd362c19e81695283db595d5a1053f1190f5ee8fe308abcb6948a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03d6491e2dca8bbf883a303b4423fc10c2a871cc707b155cce80dc95a06dac88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5278383364fb6d73655f8ebbbad52233a25fe2c3c93e619413648f6dd168093b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115e78cd19e99e1a0221a4c116b1a9eae7a86247c5a9cc1ce5b9cd79c63694b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db36ef4558887db74d7adb3a3b583fdea0f46a8f0435e692fce97ce82c594c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2992d764303b0fbeb066ae9d5b72d6345b523b7870a2320898daf4e416c48f6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5b3199332a0b89e147e5933c08e4752b90e0b5e87460539e0ea15877ed7bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2120af813bf405d211da0e27f3d75ecdecd8b208283a26df467ad83bd7369063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e2099f7d97041de4e617dd127d3e1f5ffc233df34e56de3507f1ac440d46b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48ccd1fa6368d0ed4bf19ea98e8dd48305b1999c92b62a0e6f090fac80e268f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd3b94805d8cde1ef93d4e3c0387a44e998ebefdcc2324778a6633fe499b1e1`.

The pinned wrapper trims left before scanning right on the surviving suffix. The model preserves original bytes, the remaining capacity, and the exact predicate trace. Fully trimmed inputs return nil. The Lean theorems check the empty, nil-callback, and full-left-trim cases. Input mutation and callback-thrown panics are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/bytes/bytes.go)

The direct darwin/arm64 comparison passed 3,132 boundaries and 60,000 samples using seeds 17, 2718, and 65537. It checked bytes, nilness, capacity, callback order, and nil-callback behavior. Run `go run difftest/bytes/trim-func/check.go` after building the registered executable.

The independent control passed eight fixtures. Trimming right first failed three, and normalizing malformed bytes failed one. Run `go run coverage/packages/bytes/controls/TrimFunc/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
