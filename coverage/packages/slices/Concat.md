# Independent review of `slices.Concat`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Concat.lean) · [Comparison](../../../difftest/slices/concat/check.go)

Evidence SHA-256: `a8fcfc3d6c268f34a6aa74f359d8a3618dd5ef66e747597bb7c230fe3e7531c4`

## Independent review, 2026-11-28

The source checks accumulated length before fresh allocation and appends each part in order. The control detects writes into the first part from an in-place append. Seven boundaries, 60,000 samples and native overflow cases passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3095d622875a10ff5c7c923fdb36526daf287f36010f63284389a4815821722a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e200d2e87c6a8163f9071d1f9128b6162da84dcc4a916a55651b46a742f272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6bb5337d873fa1fd39ff26e1fe2438380972fe05fa1bec7d18fcc7ee3b50665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba033bee1630db502ea897bb6eca85449728a305a54034de6ab13ed146a9e954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5b6b1e00c0dc904821cf0565c78bb3fbd97dffdc9f56d4f75c1bbf13c0de7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5b47f1a7c7d5c5de622cfc5dcd19f13285b5996b73a58bb172ee5f55ac41316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754d27e7efa76ce374eed6517edede7d217e25a21d5e271b5bdad6100a5edfb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75136b5ef8e0e82398eed943fdac72f9b9495e01e8a9d8fbc08091aac6e579ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b15c0dcff97d6032c4d794943d316525688a9dba4ea97fa057f77e6fc2952b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c911ffd6faf15e0c697eceef0ff0895435476c4b1a0aef0e2210f3d7ec1f9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad23326045b42ee57575f617e7af7046142069ea10bd876afdd5743b363df4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb4e126eeb5df9996039d1500238086cec401e246619d579663f1ee65ed8fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca26025ab5914790a7c2ca023badbd61fad5b20131dfe0d0a39b51a9048fbb6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc68466909c41df8dd564d2be7b42fba40a020d4d717cbd9a1ae5824ac8fb793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff2cdd927b37ba0e25be5a3e157885c51b09e0f6019f5e3cf590cc620618cde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f011adba52de89b43ba231bc4bf1294042f80de158c0bb847a422ad2bc4642e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a58bdee89b232fd426f1aed91874f79f841542fb01c923a5dbff672469468c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48fe011ab89beb667bf2d0e30f97105701163be10cc5f3618671ed606ad4459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf53f16436031080b295b7b0e03726564b2723e9ece46dc91e76a1d47bf19c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96f2fd093de95d4bced1979159a73c33b490ef58d9153a73204208c965241e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df642e39f40c487a31a8262dc419894fbaf9a1c0403a1a6f88bd7ee5ef45412a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cab075d2a8ca1007dcf59570d5a4db7661eb0dbf71c1c5d31ccbbc23c7623f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f735dc3aa735a7d83631d240f43a184510a7d06922279617da4c1cd75b63191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7898d9ee558e3dc7e8274ba2ac93c764d524601c5a11b70f0759413dabf6b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a2913ca53d308d5713e740f7d8211645400fd957bed3a504702f2b18e1091d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a977cc2d096c95ae23f50a6b02c9495118e3f17ad458ae31a8fb3074d7b5e76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2760299518597fa811bc931be0e5bb2824521329a5a24b40e311054d08fca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67bd21eeff55e5282a1b5460def289fe2c979cbec4e80e2872d5a6adad5fe00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `798620ca46dd9ea9a772d845d343e042dd339ed22da38f9a9635a9d77bbf4db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85912f4358d170b9d4fd41f723434266eb8101018fbc751277eb13a806686686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9cc914f279bbb89882334dc388419e4992aa63bdc9b5b4322dccc3c65a6f1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59b29a66826e3d9c707cec55bc5c4d55769af397789a309305a61a3d3fef38d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea5bd5d629fe375570623002e16a456bbad08a63db5d910b5d7729d00fc05972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184a5ec249455d8b039f1b280d7b4ec7df102ef119d73a0d933fbf65590b7d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b1b7f191ba2fc0a1b7df9af0188eda840e666309512cd5e0045fa74588f948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0938e1bbf14bdae88c58afdd1c590f861ce68de673094235e8dd0ba691860a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61bd041f0db3c4821d0dff28495367684839a3b146682cf84cdf2a3031117ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ba37cf7d72822206d78492893b6fa5916994defd386f926bdf0ea828ee7f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40390a679f815e6501c3a5b8a71bb1b452ba0437e1acbbb428134f7778e596d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9fe270f7f6020c89ccbc7a237ca04f524005777e9fec3a467569de32cd350ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc9ec52f627ff2cfd6cbe57f197a0b3a7034f8182b259f75f4719f356d5f1add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2938f2e1948c7c15511907bca6b0203da7f711c6bb9d168fc114b2fc108a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a5a3509ee9f02ee5cb545f0c5a3b1ce8f349ea8281439ce8c60eaf5cb5c3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3d2a4e8c54af2215207ae0af4a3a2a84f1e92a8d8428282e94a5a0facc43ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0a7d18d0ef18c08202a8c820106473d16fe26ea680058762d2b2ad27a487fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c7e4755189e6e74ae816c6ebdd9b71343e41adce9abdc80f30799c940ee57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2926a045fea35af51eee6533612a401787e68636936a6b46f1aa10eac35257d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5da43196c60a2784db7a1a82befc70a59043ababa1eb298d0660856cde50e34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd571f0d7d333c7d1de44e661ff7b5e7f87781cbd02c5bef7e0b2d9bba58545b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e95fdc928aa760bb3dc9f2e6061e4bd8de19369db5976969c3148baaf0d302d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e85ec0e7ee61c8d156b8933f13c4e5d64ee63d94fb85328b0e84fd9f0764a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99f125c0da408db4d776e3de42d6f91a0ca4100bf36b6296a81b61840dfd3ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427b4cc1bc43ee0563be21436a5529c10ec85d9c25737e76a94d1db9a17080d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd6c2ba7cc7d8f64e3637f5896362d29ece17018515db3fccd0d70ac4fb048b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8bdf9ae1fbfc8f3a52091a15e61c05be40215ab271e57556254cdaac308d447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af2d2677bf5a309b964ff0f2058812316f8b5450a8d5b7d53c1c6f0aadd1406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b934b3c5e9eab72c0dc4d535c8d67fad53bdb3a8f7e6b0fddb1853a5d3c2bbde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9900752c7d9e6ba3603bcbfd5562f4a6efb14470a7dfea7d2daee475f9e8fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a839026aea112b2a53f165da0c45409d74f2903fb70b9ccd88eb8a8de6ace9e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5fb4506980fca9f48116169151d6116488f15ac767e7813edf0796f3742829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb852116e5bc19f67451f2be37875babfb5c6cfe3b18c6d9307bc2765e445fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0645e91dd5e90ae15a4d779a3cb723632ff7b05ed56a68e83e099938090db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ab6e34999d9686aa761aebfd6af68e8ac4797324de428f9836bce3aeb2a8635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `855efafa8686c5c3120aff94ee3147c936aaff306ea6c78c0ae6d40ac6cf4bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f16268bd7c705f27697746ae1d96cf35e5836dd5aa43322352ee5297c88be8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f46d9ed6f3486865115fdd6286700c7f8365e5460eae3c2daf07f7a006c62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f3ec38d86ee43b03addaeee1c2e5c7ca45aef7855dcd5e6a06a010c224e3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3641b2af81c41a2598a4b645b2edfd68aa7dbaf9bec11774f11e6f09c253833e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d8084e3634fda8af840cb3e996de91887d0254f995da9a442f67c4a76f85f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2083299fff5a1dc7e9fd4a398fc31e0297657ed4f02e43fde30462baf9117fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f77e451662618382cab61cee987b449e2b9b9a28993acc9296c53b511f26db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `422e30266426b15b48833375787a2c59838dfa85542fe4bd194664b4279f5ddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb945f4b09c43080cffd0fde81c8d9b895b83547f2db4d65c47f7cac820000f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371be2b070e2e23286672203c3ea956542c435b06414087c1c5a92fa7504e3a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e6b3348fc6b9167bfe4c0ccb6262f4cb936ae1e5020f6b6e84021bb7290dc76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf25b45ad6c7ce2c2e5d7efdb98ee3985c053cb134a405438aa578ebca51e10`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e520dad03b72c68a800b37969f5843a73e687b9ed920efbe19dd0bd1400de4b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1011428e676f28e0dae4bc4e4e699d4729c051d444e49271783b15d2943ee259`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec55d04208025707158b9afac2398bb902f402ea4346a0af6d670ed1cd8ca608`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39f2a498adaa46b904279cebfd4b9bf83d482e1d42146d002522a30f8500b660`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b93e09c8a715128e8cbfa7ef092aba3b3c53e7606d5d05f9622f811d1d5ad53`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6317fee29523134ca2e29ffbebfe8079148a945b1a0480364ed9868d260d105b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b718c783716c8653d66450f0c183260f5ccf2911a473372eeb8c767e74508740`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a3a677f090f5d1597b802a8d6039721b0961a3a99108fbd353c40f4eef4bc96`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b6b38b7266a04688d2f91e8dd5663712028c046143cc046f027ff1303fc3b99`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29a3b5fe4c657b2fecc8b84eb7d7101f5c20c16b00dad4f57e80ffaf03b245bd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6e1150e2807e7e8172bee262e05e21d353b69b81df2b243913a10558cf4fa19`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bb3c4d369afaa05a3a14af1291fa62d06cb8d317fc216aff83e6adb94fa3094`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0999512b120b4298fd84be5ef2d9d044e6d9132ad2a1eb7ec7082c25fca19dee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9906ea8261df1b8b6f30dd9d14afc35a2a15e85ddf9723813cfb1436915190d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f39540b2a18d54de610ec1719cf011cbfc245f784633f5e4ed55127bbd06fd2b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3e811b4473def533bc583269a5d5f8386e7f4c2df36f49497bbf17fb6c5e307`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c338e15cfda986db72e31701e1db4e5362f6042a455c50459d1e1d0ae013cab8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5b0b144367e378aa8deeba16f0cb847a2c8c2e65edc438eb4d30469cebe0007`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33c2b233f366a1869b84454fe6903f94a2aedb16ca5782555eaf788d76155ce6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b7fdd0a950af98dec20b0a7c4fe4321abf7200b09bea6deeb80175113eed75a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a54c90602092eb73e0c0a3a5b72f64490d5300ec87d7433d8680351fb7e6671d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6518ecb65f85ab89c826278f2bbdb606e93a8a3a12916ee643ea244dab52d6a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0082bd8e5cfaa0c8327c879204d0934474aea912fb29d1354294d05ce04530e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e54dbd64a17c7132c3d85e14efb9bc1da3002aa098617c3860ba6058cc823cf6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32a43a168521c8ef15b5e480b6877071a6d29b407762b12f77b7764c6348998a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a3463659daaeaad47d5d181d5e9730cab3803660e7f6f2b998592d596eea17d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97d8c928821c8df853696d38e364ff607ef963c40dc63f26bbba0f8ef657728a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd1df76fa2de7a0443c4fcb3feb4c189cbb485d610f6bc8d6ad090fb60f9e67b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3259024ee847dc4aede8eec24c609bed372712360b7778a905d6495e9ba6006b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b516bd670c2dfa4b955a7d3da7e92532f01ad0f88028165f58f4d57a9ad1d456`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61b8bb0fe7f18bbda7478fc6424d58a8894fd8f63e55a874bb72c78748f5c033`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c934f3a669f0a33e8feb4db5756d5cf0c101a16c263c9b9a59dcb00d547109fd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `513cd0b74ad561be670f3690fec3fbf0c84734d9623b61e994fc6ab9bce7085b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d85aed32a6d90f1ba710049ac7ddc22088b38c817b9850d4e758b441576cf46f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05b086da105d51950ae19d6ab97d4595e708ea784547295b7a15be1ccd21adb1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2996a8c664b8750bb4917dd88b91939e16166c46ee75b0d17ad5eedfa5316e55`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85c13514efeb87289e04b2234664c1dc5688c029af1ceb1e9acc91e6fe643615`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b25fb5068402eebeac4c0d41d12ef40b33140358179000d76168ff19780d0bba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3672c8ff0dc7e704e8e39dda74b38a3818c81bffd265663b87dcede32a2645cb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `076e7bf80bf4ac8084be12f1f98642ae551dea2714cffa4769a1c4613fdd84c3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `433b2a49d346df34a650adf19b03621a40a9102be1d61e28da1ed11a1842467a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89b5da1bb870b56e412cbdc4e6898c01c88f419109022a805ebc8637f98eeeba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18ccde30e5a1777eacfc712517d9183ef2bf05ca9745ead879623fa0d4390df0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fab24ce6395c1f9b63674ce5ade70617c3708c8542c20e2883164ad482b77d47`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83fa40ffad335276760cf5d9a2fb2027b228d08fca0f7df617eb61acd13ebd1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `596c1a4c2e65e86247637e1cbbad9fdc66ffa868a00c51c7eebc745cd524b10c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94714f9613c07eeca949036f681e9ec001300be61353321bc9a730e51728b56d`.

I checked Go 1.27.0's cumulative native int size check followed by appending each input from left to right. Before the first overflow, a partial total and the next slice length are both nonnegative and at most MaxInt. Their first overflowing sum therefore has the sign bit set and triggers the panic. The model expresses the equivalent total bound since all lengths are nonnegative. The zero-total path leaves the nil destination unchanged. The theorem proves the flattening order, nil case, and overflow message. Capacity rounding and allocator failure are outside scope.

I ran `go run difftest/slices/concat/check.go` on Go 1.27.0, darwin/arm64. The comparison passed seven boundaries and 20,000 cases per seed 17, 2718, and 65537, plus the native overflow check using zero-sized values and a bounded Lean overflow case. I ran the shared control, `go run coverage/packages/slices/controls/SequenceChanges/main.go`. The result leaves both input parts unchanged after mutation. A mutant that appends into the first part's spare capacity modifies the original backing array.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
