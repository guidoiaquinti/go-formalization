# Independent review of `slices.BinarySearchFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/BinarySearchFunc.lean) · [Comparison](../../../difftest/slices/binary-search-func/check.go)

Evidence SHA-256: `672a20940f7242e0cbd1369b9b26cf88555e76f1daba0a8be930974ed568db2f`

## Independent review, 2026-11-28

The partition theorem uses the comparator sign. The control rejects advancing the lower bound only on minus one instead of every negative result. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `53c15a5cb03e4cf330c700fa47b018e19d9bc73eebb6e586250d474052c91de6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70404a7f2abe73adbc4cd02c57b37fa5d04664040a35639d6f4489c13813d568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef9f605cc27d10eb0cdd8810564233530514a0e7525df4e54470d58de6c4f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53a03e19f4d1c5f69cf4c3b1083246bd1159cdb241c8919e443ce18aa5c3e80a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d93ca294f210b4412eaca6de8e4686a0c0facfb71f73e77ad775edc9ec31f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1bb053dcdbee8931bfe2a76ab09d93b2e9f5bf0cfd207072816b0431f87550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec9dab8e36a7fcb9e02935f802ed3aad8c3651dcca1e03f53355b2850cad6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8d68ad8859e5cd91b68c6e6c609bc2b6587720972705e1bc9296d626bb60cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d77bf0ccaec822e1c3e31912aad0369472c76b07a2d95c7c7a8d305aa53a232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdabc96f815567ca5b20d21d8391fd3c3ee41aa26a010687d62075ab62943018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6647d8a5c313e15e3761223a4b21260f06c4bf44b9c32e9dfc852becb9f24b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e22bc8cfe3d600f377cc2874fccdc0582df221639dcd045f24761bb51618ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd6a412d4379c14b03bd625b241eef54b09ca89a016896e5ca281bb181df4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdf7155e57dcdf9d6459cb1bd8b2f1919c4db7bc35d31017d573ee9e3bf7fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f9099c3a50f54ca6c70a80907b50e4a09c9050009f008f4f505c16f412190a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aed3698f20e5dfdae89ed41cd7e002c31656c8b23cb72e118cfabe421d9b10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7206b5f303a06334c969ce221710e7fa3be08bba1d148ed2443071f7854fa18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909783f2f0e610a8dd9f02fcf6fc8dd2436c5df8b1792687b52b53e9b03f380f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7edeaa2163a6952aef0957e1f6eb6d4e38caae4960f909ddbb7d92ea3ad476c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2e30f284a057b83c6304e3f75854e750a1aee8c07f6de6b7dce948992b9233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a387c66e1fd16acd583e847f51441d687d406d995323282db8cdc6a3c1766716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d26a0c11755ad02d8228ec84402b26ca3bdfb16a87e393db464ff98883cdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1969785348c474b98387976b0e42cf257d8935745f3587c5cb14c55888d45bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69155081f452c1ca7cbe7b1d1ef290e5af09396316c56109756a229ab6fd4252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c816ad6283b3aac21bde8ae915caed8a6b641d00966bb753513850d9e0a3e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750452d3e23b2f4bc0362cfefff6b0081588f05af18e40dab8dc9aa4b1eee92b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a294c469da4da713fcabc17ab60b6fdf18988f4cf6ed84420a9f8d44bacffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a3be64bd0cfff6ce6dd2ff76211f6c373c73590f969f9f9a9022940da8e67c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0221c2899478ad85a09346db187ea49ee5164bc711ac69cc775714ad889d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8181964379e0a9f95921b17f90f716edd7c2846a7b76509a214e4b5201a9c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `081b52cfa142a27fcfc9c68c8c32b645354069bc6eb853fca5751251831d60bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5833f941e191379619abbc1618544e93ea895ae7a917f90a435614164e25c9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a347af9b775f0f2b039e06afb44dc5359cd3b325d522d451d5e93c7a0da2855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a653db1b49d6ad4783e38d876afcb5b4863ff6400afb60f2411bc1f374021a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3e1dd63bc7543246f71553147d602a4cd99e137891190e46d24bef8d923d28d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00cda9f420fd16f8a414b7964c9e61e9ce6fac6e7b9f4429b954a85aacd2296f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569539a43a91ce25b37816bc27880fab57217a005dd327936a2f72e1dacb29a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a4b8b4367d0715de8ab59b36d7a9550dac759dab23ac7ef01f22671e527965c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8180b52b9012f7435bcd9bd4c0fc2dbcba6a0787a1166e6896ec4171bc70c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c952ed1a1752c9fa29b6eb7fe6687e62755c9692ebc68fe482a20010546dd906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b352d329dfe311fa8c3854472034b6a2e7cbd14f85a68406fb90d20cc9beedc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620f83289c07335a8232f9db940304e1477cda5b0e9effae8c0d6a2bfc569454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56463312f973cf08a8d371b6c4aff3fa5fbea50d1be11dd33d3c0c412440dc2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c822ff7c21643525fcb5ce719c835bed3f8e4628fd7c832aac4d86b355d33a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1544d74d14cfaf7e0a43741c6c313cd2d13c4bd796b3ce6218bcfb58a66328b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a856c3bc879822e98d4eba06725546d666e99ffa7329deb747b2cf47ec3739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efee6fa3943f28c1827742468e715bea05fbd6e48fb10d7432cdb08df119adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2fd727dd79b27f1e0a09b04d671304c60f4792492707796f5594cac6e9d7ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88cb66bcc600533c178fdbacd964752e63b0d79cc32900a03479c6b54c5a0444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `390c5917e7543ff8ef06965399feee374a8bdda8b519452c3262f2cf18225902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1b5ec07109d50ab6c91a07d6b6055211938f73a7778977862f16aaa108b190a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e563099a06c410ae1ab5d858ff9112adbba3059df4bc8c2f62b32f2404cab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d6225d0878e69dea83ed48979d0353b501eac307be322104ab3f6b6f571af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e1d94ca42dfd7b32eff7dc289c50fd97900941d1aa3c33c7e5136a6f8f07ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f10477ca94237087f0931a7d8a3dbbb2e7b9cd350d7042350bed602790ef18d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2487d0406355dbc7516fe26cb92c00a24d11077102e88fe027a64dcce26148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73dfa5a17719168a5ec759c078c808f7b2ac53cfc275ed6f85e5be4fd6aa72aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `222aabe39dd8a75a2ba071162b603fb2c33e3bea3ca8517c8f4594a370f27ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c2d571bfa50070b2f017df8c7d9ac7337e8b7b8cb3e49347b1ca3a77a84655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0f3b8dcd25e1f4de197a6256e07642a1a005af22f0bdf563a384ec41f52c01f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68fed76d659f89c76ee1f32f877d71a1ee51562e3c9187a2fa218ec2fa5ae54d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cdb35763789527bd4d3602b865315e5398c65451f8c43b38ad6879cdf7c391d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc3adb781c0364a3ea7f29ad9a06107a0d92be717e0a3951d69b368060a235e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa78433d71d3263e164509dcc858dbabc9d1c0e2a0762e9a98588981fc8631e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0051571cfd1dd2b3903e8d25ceabccea7261f820bda8f9df9d0394ea948d083d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c637a52eff4c993dcb83c09a93dfd2a9fb0184e44640b73c4aca40eb7d1a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d245d91022c349beada82d8e6f96b9f68496a75f49fce4c9ef27e786c6ea1c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05950dd48aa022f9cf67bfc6a3fa09ae13e2062e644031578215533b33ed83fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ecef06dd2f19aa43077530d4ba93df18a5c797ce405d1822a2910a260c55355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bef1b14a3467dd0dca578562258df3c658d68869e859f01913b4246ebe236c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a93bbf3b9de19a421ca01ed8819e96edc4e1f955bac2ebd8cd67c5916aa9196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ac3aa84e1e24ac9b9aebc9bca2e79970c20536b4ca3bbe93025a7f8d3ae4b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd5da6a82e76e97ffaa0b14b3131976a086519fbb0d87f7a8fcd48a0dc04c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c53febfdbdca06f1f042adbad6c5b665f20811a82d0b98e8bc4f3a4d9d1fd6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac0346b99ed454ca14c5c1aea0e8c6580f0b5cfe5534f0db39474b6956f89a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583db36f02828d68424548ea5dd4f19cf5db53ce85f1f519ee542a0116760d92`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98bfe74a6f0f5254edf10133d9abafe5c3b8ed1082e8fe0af9c2625d4342a6db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `094d5f72f7ed817654ae1979c7dc3af7c2b32feafb8fc91fb4e8caa44f6d5dc3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a30c77a4fdf27cbda2cb8e6ead3e46223aa07529804507706b024d9ec024c18`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17fec7e3a9a0f22c6ec8de045752e4ded4d14f268f5cd7cf3512d64aec20f0c2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8b1fd21fa98faeee49cfa0eea7415761de96ec2906a02c9eeabee1672fbd645`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98905a2cce9db26416d988e5a7fdcc42b0fdc64eb392fa92a6a2ed3e6a7a576a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43606b1dd7e2cf566d8c035dc6e8795e8869f8b37d8c0967b0cedd225c5e8285`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `980a070d92f58c7f9bc3f72d1ecd8fde445c8fdbe140f8363228ffa77aa5dcba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b003aa02531e52cd960a95a1d5bc7a9a8f535cf10d9ffb464ecb90e7aef49d7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8024ebbf9be2bd72e7173f6f5ff605da261475c7339278f5bf74551cac54f98d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `079dc2944b1aca50cb27b186780c9c7f277e40e02fc7d89d765ba9e1ec258612`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c1285de835473674da917984ad84d65aef41f0afe89c6d33c61e7bffeed6c98`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a222a4ad2d18387828388372e018f65d1b5f650b9f5c6113a0ba6adfb469220b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c600565d30009644a81fc511d3462334e58dd79cc7912f4b0789ea927590fab9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba76b021b4ee7006314b4360a0a4047d5d7acdb6dac9f2451ae604ca1d99ba4c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c97fd5a74dc32d9d145c459b283ebb90f9c1d1ac4c5f3b17ddd7fa1b6c58cc4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab87071561937d21dd9d59ef07806b2a915bd91424da7e557a1114f6f387d293`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52f163492c1bc91eb991ec7d006a99613c9c4adc8af1bc1326d5bb0d0a37dab6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1aedb7d8937ea5f4194a2137911da6188536ee2bad1167f8a944bc14fa4a924`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78193d660603bca318dcfa572c167e56ac9345033cfe8dbb13df9be2b82ebdab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b8ffcb4a0a716c81ff5a811f754db2f0e259cc9f12c18977d08f3a5c1ecdffa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7029b09f68b282502b0c621d25e46b7333b0f04c22da8653cba0f70a53c50831`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b17c55000bf9b003b0208cc650a218c0c1c7357e17e4d4715d1985298fce389`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95ba97361e21897be4240ae0d6a114d4a883bf03fab4912fe42263319110d987`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97661026838ebded2ee27a6cf9d98ff2637314e1827a6a18898e570f1ffd8559`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e61e452100eb6254fe035565b58712aab934ac4dceeede332c2aab9ce0f4524`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ece8a486d4103f88bdea117a877ae06796bf01dc0986ade6878d2dfd2e3681e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adfe62d1c079088563914ec8d3f313b7f6b3c0668fa8c357a87703d512c27491`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc6510ba68469205766023c121f03aba71f4973fda79efeeffdd49e74d1b5cf8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08eceb5f15efacfb8b7cac2c65a6413afafa67682d358084e77fcc5a15bdb5ab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fe3fe0ba5b18d273487bb44341f05025c7ed3ccb0b80f84a8763790712f55ad`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f88e14e683ef98b1588fb66cf3b87f83890bc4172f4584936c62794a4c142128`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `254d19c28886237fe37585f75c7036bedb204d7332ce789f65eaaa119866dc31`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae746faf75310253e26e515f2e6d789d610f81f2a2f9ce88c60173830653d586`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7b9b5727fbe8ca7c6f58da308ce809a908263b9f9b321d0a53a4725d9c8a03d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75419530d4b77fec16f4d714002c501d9334ac91a34a0fd246e605e24c2d094a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81634397d1701310bd87c9f9475b33ad1e22c3eff74e60e8c8d56485e98b9a88`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7528f3b2f954141ba570cff1681aabd3dd6e7c07861fb475800bff706829a764`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `944554b99a579c9576dada586c010c54df9679af46eca0a811cedbfe34543d8f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d07458b3f063aae38314c3f51975514e704c1c6cff65ec8499f54c64edd2b61`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68876fb605b3c22fa0302f29260ee744bf3e92618e89695a9dad1d4282cb5fe9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1368c357944333524eb5c0d9667cdba52582a8690335bbc533367b2fb92be15`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `364e2834c9085d3f8ef739c52607721f8f7c75ebad03d1e8a4e343bbe8b978d4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9bf4aea9f4b92e6750a66b5df2b622146b4692fc8f9123abec9c0547e9dcac0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7702505c05c0c0f34b1128323ee20e7fefe04c93ce3f89d32a93e0e37f6a0f85`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5259bab99b042d8e2900d296a24a27867aaded74f1d023648e978bf4ed17486`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37d45e5515e20a5b92a3475470cbdde0419847607adbadce132e208bb0c721ee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1455aa799f3df5a15617ea30ae130079a057208a514ab02f32d8766fc1224bf1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `140ab43f472a6a96c0f35ca0f8ba194b385af9be8bc0b592ab9bce3fabbee30d`.

I checked Go 1.27.0's loop in `src/slices/sort.go` against the Lean interval search and its partition theorem. The unsigned midpoint equals the mathematical floor of the average of the two nonnegative bounds. At each probe a negative element-to-target comparison moves the lower bound past the probe. Otherwise the probe becomes the upper bound. The first nonnegative index, or the length if the suffix is empty, is the resulting index. The final flag checks both bounds and comparator equality to zero. The model covers pure, partitioned comparators and return values.

I ran `go run difftest/slices/binary-search-func/check.go` on Go 1.27.0, darwin/arm64. Go and Lean agreed on nine boundaries and 20,000 cases per seed 17, 2718, and 65537. The driver uses int elements and a struct target in ascending and descending order, with comparator results -7, 0, and 13. I ran `go run coverage/packages/slices/controls/OrderSearch/main.go`. Treating only -1 as preceding gives a miss at index 0 when searching for 7 in [9, 7, 7, 4] in descending order. Go returns the first matching index 1.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
