# Independent review of `slices.Contains`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Contains.lean) · [Comparison](../../../difftest/slices/contains/check.go)

Evidence SHA-256: `7b5136e7be637f223a8ab257781544fce0e6f6a937d19810e4012f778dd0fe0f`

## Independent review, 2026-11-28

The source treats both zero and positive Index results as a hit, matching the existential Lean conclusion. The value control rejects a strictly positive index requirement once. The differential checks eight boundaries and 60,000 sampled inputs across seeds 17, 2718 and 65537. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `834258bdbdc33a43e10cd79a4ffa4e67579424752c11b494650a99ff9245ae69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76e95b46ac98847ee4b68d5d9ce043cb334b7d4e9031c98e7e540476f4f8150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70ca8cc475a685b805b3a7b5c3c56a03f559d3e3da6b583d6d79d92e6eebcb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f726f916f8c20fa0153684dc85dcd912ee4b388fc039ebce70b0585a1217a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5620bb203f0e2aa051976a4abf97ba02dac3b7e4d7b77b6b32f4d0caa47664f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1769187f86fd4ebcc3530283c823c76b0ad654858b3afe1f53587ead05b5c095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97cbdd2edab3d3b2055bce2451ea981d27f98209c6919d997daff4e08cc1404b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a20e60737f5615b0e9b9641a4a5fba7221b1f37445b3854c4dcd9c08e4d3226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c221fd0bf8e89f50060624d03863474cecf049e992414dcd5392fbf24403393b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562e791d8ff48ef8f819cbf4a1bed561049ce9ffed8c6ee16c9167cb19a20836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc0ad056f25aa99bc329ad445e02f51ae29e63692386da9c9c505873d206a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af095eaef1d229ce2c2f8d2b8355a59c248650ad22c9a34926c85dcb52d54cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06cec512640deb0feff4bede1e9cac642a680b47e9c0deb611b70db39e92721e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07105235d6c534a5bd6ad256f99b2d19daf4260180b0d801f377a88daf4d0447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6944deb2a683c772163a5067e45abd6600f8bc212fc52feeb7b2e688eec44af4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21105894809513e0413f1f7cd59eec0dbf44ccc61246332cf2fd743c3930e9d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd18fd8b4048f49dd4d99f3242052c08ebbe16799dab7d31e6ac5adcb326cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168d6f057b38b145ea5c085d93fafaee7dcee44c54487e2cfd0752a75825ade4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0bb9689acf9bc6229b78828e72f31f17a7ff9c039157cbfae69125e0f462ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020320315346965fe7ff30b788cc01a80b02549b1960085e83d8804c6152f580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a77b99a48b95814d000b17bd5c3f4a1fbb6a8c889777ee08eb71a2d81fcdfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d169a69b51f2a1bc22e20d307d67570e964d2c1e15fe605361f0f9855d20e63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2df406ad48a2243acd056ab5da67c55385c678694442e3dfffc0853a08dc2d24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6f7e7778fa7465ee2d80eecb6d52341cbaea9b001be635b35144f408a90168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f582443ea018b991288a099bb8b8d7781f77906146708eb6bb41a0a9732f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d2c649306409b5b5680708c4fb4440f7d0aa4c9455454439723d3efea72d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ba580a0349ef50187634fe7222c812e23717a5bc87ef1c065072da9daa3fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f492c27091cf465b6e17e849232bf422f3363df8adb8c0f41bd758a18d811bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839f9a527837ea7a21f4f9a23d716abb6cb415e9326eee4a613da2496182567a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4b6d636eb46ba59f27533d41cbdcf723b4a71e5f06001186d388e450d27fac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c924888430e967fa75c4e389a99175b5a47437207095790a161e4f6f7d8c95de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595fe46fff80b2a5322639a98b541e8b26db3095fdc69425c3f8e24f6d483ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636b31231cadf185a459f96597d06039b1ea97e2791e0ab7d0ebccb44005499a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022a66b9b0c16600cc90076ecc91d7b54595f6d06257e16d1a0c4b65c90977b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd40b42e3d5a6df223ce1f376821138bfda8c30f6b26d001227d8aabbdbbcc08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6242353ea0142b4a5f5dd24131b863e2d9f213f991ee50cf075ef5b6cd3d827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be8555d616b155609cecf418e5d007bf9f9cabd063f2a14496f0c3194a6829d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04831dab2716ed32f7f37039dd1076504c880ab2cabad13ec5dd5d1508cba887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fee7fbf07a1d328d435a50402a97f917d0de737139bd1709b9556899828f580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a5d3e0bd634bb43754d14ee38acf9734565ff4e344e74a390a86cf3185ad52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d9e37afd837c765c472230a6945ac743bf4fc9718e4396d0624f0060e4c01d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7b7fabfff776e5af97686a5823129c1247d0fef569471276bf5caafec84958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcee31e848ff03949c883295de52cd3f5d05b5fd04c51c4138759fbd6a9dd256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6adcd82e2129945f663d15bccfd397ec9dbfb75f4bb11a3520706f564734787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ecc93fae1aeb5967ff0f69fd65f1727ebff2fa8031e51c785ff02f53542a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c0fc1fc3f712a3db370fa33866eb31d48201764067810587f169879749702f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2305af2fca6e2be82310650f81393c0b6ff2bbe68b5d55c4446cfaf3c0f33ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7712b328f4c94650c10d43e8bb5a9105c827093e01a0167c963eb0f2a22d09b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4766fbffb7def8f9c03b5671fb56bab91ca5faec6d89fb522a4f47c7f183cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adaa6093d591ebbb7fb709c162c84b061ee40f0a0d0f17f1d82ade6f88cef9eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1a73d33413df6344cb7908fcdf201f3f148aeb6c69ddd381c8e5f4280084fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e797bc35d6e12cd2a41d0473bbfd47370acd287762c08a6808f27fcb526d63f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d890fbbe1a53c9d988101ebf879158f97bba6417e9825dc68fb5367d7b3c8a66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf5015cd50fc4a1d4ebcc589ecfb912472c60d989107994da26dbda1ae06e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee7b0d29a22caa6ca00aec2f34739f96abf9d3313084c7a52eaab08e6f630527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae49c613996b0004cd1de38659340cacc264e91860bb23ef262393b7af43f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9942212c76cc6556aee35bf3450ed83cbe4719181fc93420fb37a9d604bd03dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `083fa1760696b72850101df5a365bf6a5f5a5eec884064435c9c9d380e91281e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f293f40250c9af470ec0b4d442012f8d655f9a4108512d24a0fac42496f36a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b479ba711eb8477b4ba04f9a77056b0b309ee6e4ad3c6b732715fe1a78d44678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c8279919b3d9d4abb2bb530b0a8fbb9eab76ead1ad99f0b4622913a80d976a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a687694c2df1336311ef11e111da77b734b89f8c672ee0c46abba7644de5a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `945dc0213058dd252baa6503eb9f393b4b3e67ba3bbe2560694b30d1f99534d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d993084091861dbf47323a0980f52ce14fcdd6c92d7c2e4ecad3b1bcaaa08aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23c342282dc8ee1ee04c47e838ec6e3793de1bb248402159d786c9b7ed4ea109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc6e93fdb606b91746b0e602cb1984d3f52135beef6b444fd49f61970e99606f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dbd45a0d984a6b90b2d9d0515984f3ce93af8729bbc491f3862ed0f6af05789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98537ae6f384f929516f03abdb61def0f0edde0654cc3404353e8418bd816452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c077e39e21bbbf27ca13dbf6c2d467f0e62a66fcd302e9f3212a945b02d9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e57e8b1bd4854722b7cdd1a134450d4242970dca16dd21bccf10f5c7c5b8196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d433a403ed9ff1451a274f228fbaec0492e5a3533e408dbb121aa617787e887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cb22c9c70d783414da8473c9be8148541bec6a5a3d467c48043dac3131a187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae888474f5a8394dc88dbf17ed47d2dc0f21c07a9f87ead6a702a83958c24e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b693ecf249bfd3214db015611fa88592797eb5a282d948d8bf20535a800a5d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bcaa220c15735db721e66ed43d143f6a82e57c8d7ac896158559903664f82bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d84e19dfdb01be8c2ef796f3c92f3056c1d50bfa93c22ba093a18f8dc4867fa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ed85dfc9911cc23bee92afb080267655ca64ab447f51a74d76a08104522d045`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d57025f142371e44d963232ea76ac534d69feb925703b20cbecf65b978af8d7a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee445ca9ae8ea83f303dba9dfbb0ef0af5d9d834209b0079681e7df573f6a059`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d85dbb46d0828c0aad52e207805d8842fe24789b195e4e416ec4df47e4d3737`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b72dbc8f16e9177ea8f01597dc9fca63acd93857971349e59fb1475a5bdec43`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2788a6495630082b5991ff4d6490e2893484633f07ed24b5212404e5e3e6b19`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38bf4d009c7374916df9e83434cc450d6a1d7d93348793d1438b7f6579c64a6b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `412126c03e1531581a6c36b537769b159a063245cc7a415ea3eb601798a97082`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e3453da4ef28dff75ff46024656fd5147fca0b0ce5f060667451facf89abfaf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c99f8525729b6a3da9d4ea63fd7b79c114e63ab03e2e0eb0a5fc6bff1fac73dc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd4b65a92a333a88e90003bcaf27b2477ab751322b6985275dd2d2b70516e317`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31a115139e38e13e650b2db44a41083bdb11257c6aab1faac6e8d9d582de8d4e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f906a79a8d9bfb2c68230d89739e0fc9d4600aea974b5b9c4667f050a00ba28`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df1463595047220a0b3e4040324ddd447ed889d2ed074aba59fe97f8a1270e8b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67575129aedb3c15dcadecce86ee312415d19df5ec149c80321b8867a801090f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bcc7aa471fb408d2a973f27c38b7e10bd684fa53505a73a71f882f63ec495ee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30f8d43172f1601ebd005961df3e29baa8e6229eee3b6bd9742c7aab43a3c23c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c014e10008cd976f24e874842f04db302e40afaf448514ff237312527d022d0a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24be7e8aaf8710dded47d3dd235387d0d97cba1fa428312d9978998d37e1bbdd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d39320ed639c88f8baad6e38f1ca8d528c3055ab14c33f9ca5ccfdf23c5d3982`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15e0dcff3cf88bebee0684e4b4e5a992522329913c2902065aa45fe23791d487`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2bb425a8376e74016da944f53a90d8385608b346cdcfaf4f34610ba829d24f6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1593a978ea0e13750767ecbf7570f2ddfb407442277268fb535aa15b35f626b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba0937252f1cf6e3130775fb26f3a907518d5dbe3813b89382056e5d71b55372`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9227aff58e4df79e50e86d24ab1a9502daba5c36cf32da298d85b886a14c1b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79724ebd80b4a42c8e896dabe1783328e148499eaf0a9d2553ba75e035e3fef5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f06a0c957ff3a836c76ac1233f58ebfc84b324c5d4f40177ae8f4358cbad02a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5407e560bd396765b8f29f1954c6002bbf7656d1c5c3e96b8d550918ef9c979d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fab426c86c5235df636a25bcce8658591d7f0217f87d3aa425cbe1cba5e9e3f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28e27e0f0501dee5225c1425c1400ec3373bc92e79e5f6829f2565704efafe2a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `872f592d41bec524a76d6e4190d9bdff4c2a908dbaf0d55772eb8afa9aa5a276`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95bb0f47f64e0d659e52780fd33cb6f1fdd2f18b60a3d677580ccc9ccbeca0ca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `561d5de686140cdb5d55db514f9e2ec5b6a0c6fcb6148d2ce94980be7a95bc98`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71ae6979b623bb06b6bff0d572b0b5e07974a21561ec9644ad1e664de2894581`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5ae8aaf17ce85c68db483e2967883b44b7c43f74ba43fbb49e62df03d11f833`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df7e8d2c759c6d701f77b8e3d85cbe30f3771448bd6cf013ca20ca3c315143d5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3eaa9eb73f1f0982a666a076a64dbfb0fe693c13ffa662b56a3b0e42e2f28df2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `265928cdb55b4f709a845c5cf28ace33fe4ec3707da77eb6632a2ef2570eeb2b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d5a3d49de047479f8f6ce8afa7f95f32846108a1e87d025cc9560d57e9f1133`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e945cce18797f35cd5e161cc0d5129be78177aa42a4c72c1cf0f688073428aa5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2af4e6f3e7095be67db5620c058d2dfe5811c42fe7953c49c9b93c79e58b0073`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `160f8f1669154966cd51c0db4c39a1abb7c609992e846e4e48d3e832b2ff083d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb9a6d33b09c583b2ef781528a282407c61502ef1e9af557652a234b164a053a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3eda658618b47f4e7b8208057fd51bb6289e20015b6e292b13c06f9f634ec1a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3c39d6c371ab5035184599c01a92a1547e4603a0046dbd9a0861a9ecc92c72d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1184d2c6b23afc637dc893d48dd2d110b0ddfef7a82a03e1b9b3b2e19bb8e419`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a6bfe2e79a1db27d983369345fca080e36ab606473d52a77bda1d5b99535216`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `724c0fd2d24653e7598788d00093d9a193e6fbedee0071aeb8bbaf2ca471305e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `411669f53c1d15945025950f2dbbba512a261d8e8495a79b4339f969fcb18b78`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73ee313091e03c6686803436a5a08291d6d83ec28f009e447839777eb7ed53c5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c15d727407409a7cf75e4257c93ce15962eea8f8637ea995a476aa8484204ef4`.

I checked Go 1.27.0's `Contains` in `src/slices/slices.go`. It calls Index and treats zero and positive results as hits. The Lean wrapper tests whether its modeled index exists, and the theorem makes that equivalent to an equal element being present. The model abstracts total typed equality and the differential instantiates it with ints.

I ran `go run difftest/slices/contains/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched the independent backward search on eight boundaries and 20,000 cases per seed 17, 2718, and 65537. Boundaries include nil and empty slices, multiple matches, missing keys, and machine integer extremes.

I ran `go run coverage/packages/slices/controls/Search/main.go`. Contains matched all five value fixtures. The mutant requires the index to be strictly positive, which fails when the singleton slice [9] is searched for 9.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
