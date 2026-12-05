# Independent review of `slices.Max`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Max.lean) · [Comparison](../../../difftest/slices/max/check.go)

Evidence SHA-256: `d5223b96d99ead5606671d763b0a2ab1d4208176afb7da7e914b001cf4f192cd`

## Independent review, 2026-11-28

The integer fold starts at the first element and uses the maximum on the tail. The control rejects initializing with zero on an all-negative input and checks the exact empty-input panic. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `75b8596af588d1219e34c4528a50ec045bf9da32e49ef8c452af514d60ced3f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c4eac426423659cdc475fca96d89d29e1602d8929d641965d08192c6b43c422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `521942bdeb4d45bd5a8c980a0f691a3bdb415752b328f12045d3724bf0bc729b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2478bd31c4f849e83778210c3284ec82cdb1c1592cfd52f5ba88fc5ffdc37b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a9c045e664d81bde65f77af671cd9e0298703efa16120f4515cdcce283d054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82446cc19c3b6bedd559e473dd2d254b103f12382ef8d65ea58c28b108e5903e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61808d5e95d8c87dd968c7d1bb12d31130073df67e1c51c347c72b1fd0c96e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760a9232e72eadc8fe6f579c0500c026c58379eca886e2508a63bb6ccf5d82bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40e89b88968192b9a2ead7eed572dbb1fc96360f8777b4126567cc4962b6d6bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `124ee808e517ad1baea3bd645d0eedc392ea6a623996df20afa3f65fe3613020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66ff727411d94f9863ceedea6cc73929afe4e5e499764954f6de898bfd00b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ac7ae6ce4bb09bb9813672ac7a6de3ee06c46fb6d4cc70048a61cb5335893e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd11564aecc5b9bc2631e31a02d682b15ec401b0ec9bf191c19ea3a6c62f298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `708a33b0d1e511d92eb800ee3cec4ddaffaf386aae6281b40be364f3b6443dae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba233fed85008155b6520b93f087a5a0749c601c1d59724250dfbae7a603b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e0d5c27620f9c24ba6fa6e9f091c352f91b340864e14ae78dc2aac75b4d76b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `234590d2e488271627af7196c1d8c64dad9dd808d5774c47a71570940edd53ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a07791eb0e6963e6d91936389b05165e1fc1a24a1891e8b0c068460afbb5c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb52997ddf9dcf138edd46565ff4a37f0d0d88ef2b7c4cf18a7faccec03ad223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfdca196d547b8e5e07298ef57799c229fcb3761fde531a1b3377a1f8ae754f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616f84fe2859a9468fd2caf605ab67f6f902999063637564bdd90773cdb706e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `389e1457f5166d90bc4d6f28eae0697d57b3818e8f9c2e434025df52d551f6a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99a2904d2c733a378adeee1c2a1e7abc81caece72891ffbaa05d98a8a53429ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa47b01c3fd4bb5527d5fc7a871fd1117d361f621bc7749fe3734b64d9a9982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363b24533563e8da85bb6a7132cc5fdd1c4be52f2064f04c0b699c67523f2630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75baaffeec072226de6702fea540346b645156bc283a18dee6e399d2c9189137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a95d4f33044599b29f5eb18caa6a816b4a9c3bd5e33f102efdc7e7390eb581a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9cbe48bc2b8ba9917cedbc4440246a4ca75aba4100640212b78783642bd64f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21105fd220bf6de58ac617f7d64b695e1ee6cc5cc4abcfe437c78c8abd21169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96144b0744c154c69a0ebb58dcf74793c25edb47d566b5a0ca06349c337f1911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c050686ff385ab482cd3986ac72419eca7bb22f65e9874a26003fc565f58fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b3219546229c74b3589b2f6bc8f56a40330aab08eecfe9e1bd1b4ca397c40f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e189e9288fef6966f0b531d862e80c7cf4ee6e073327e9a72958be42612bf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c06c4d03e3403026570f511b15c0de1eaa680934a07be18922588c7a49dad70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee019d33e9b016a7c8895ac6efbaa569a06a1e71d1af9fa1cc6d11fc782e8132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630164c9a7ad8f4d78dcb2a5b647628dcd5356ed52b1f20632b1b8f7708909db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a986faf5f75a6f51915c33343d2e8104c005ac93da6f314671c2137e7a294fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b57dfd79f88d05f288eea62da37bc25e333490075aa62c54a91cda8d8421be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7370efb434fcf375265da71d1f92913a0b096c7ec688ba3d5e01a4d04acb4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ce4e7f615636acc4d347090d5c7e00e93122494c657bbdda65e4ec0d754582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d7c1a6653e7f55c79e483febed07045f858fc4fa4351cd846dd51ae6da084f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6f5c02e5f1962ecb42626f9647cffdfe663bdf7268fdaa3b94d602a5553088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e908251315de7d71e5f0f2ada01f388bbe6db8974f4022a3a6607752a5c78b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a3c73e3cd23fb8d9285bac9b11a8c50277ca41d10d0cb0ce0f3323f49f676ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd52ba818f08c2bb14b73513377160664ee3120b6db13fd7bd55c3164fa1e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5761440cf8a8cf02963a33b0d7016ab0a7966a43c648d928f6c643c4137e641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4621a94cce8302478973070f7037ddf549285ba2c698b7b54c9f44ca957c14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b76a3e796d4dc27283a590d1461d99259e7ecf77589f602d94c8fed97e64b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd440d3440a5523b49f6d29a4fbe69ace2a4501561a2c41e7cf7439f08ace134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308da47b40da8d0278f11631559089202aae44259d0c6fd96f66324fc5f30c59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0eff655f84f190296aeb6eefd579f9f59529ac3e395e9d9486ff13bd982d064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abf7a7045c270db055915a42e3171be8ab8f61e756782bfbc5eaa1bf578addd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8e650b76a926460695e62191ac3b0648f3f8b1d62ee7ffe16239dd8f3fc8ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1848b554120326ed0f185b7032db7171305da92ef7f314b304032bfee151c8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c4b2bcf586a018649cda3dd231002830fa5bcf24afad0a6c95f166c2b97197a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7132442e52a952cdddb0fe1574b3057cc1e7fb76e334f83649558701cb52989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be785305e6c4950bf1d34edd92073f36bdcdedd1f371f9e452add75d2641b794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447282a1524d71a5866401b43ba9be410f8723bbe7e88bbcafe053ca1132b62a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126e4afc3852c18ef0fa4a9534ba04b46acaeec7d313678616b1014634262c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b206b1ab811d01df717e2fe9303205edc83f81dd95d14fcb4030f8b98a1b6a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e03d9a77dbd8244a4d357793985b6c2c75a16692718282f43268d719fb2b83ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a102c60757729658400585599445e08c3d31173171198131800b688be3379cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb77ce93350e38e1925b297a5603479677238ea3b66d53e7b71f852c702b99a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169593ad05dbd45d03d55ee1511e435740382df677ee1cd1e98228d93fa4e00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889733ab3d722e2e06c11586bfe2ec1e376983e46b24522b6f42a9dafdc8e837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7e60528ac21d01fcd2d97040c305bc8cf14534a8ce1abad69e810e4a0869f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4912f29459120b5d88036fe3d5a39eb6a3a085e24c84064d7c7ee6e42ba1c205`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac3227f05f606c074268cf07cdd864931393d0e8d5fb9e3528cd5de8aca3a509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5834fe96d139d0348637e4b108566f3d872c07a3fe146380d4342727ea3394e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04542b536cb6ddb7995c95849429af87289051efa5c77d22c27770119242e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889cb4af53e3955b437ba23ad5d5c6ed72749b64c9ba0e98cd86329456769f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0157ba1d9f461749eeae5a0252bdc8470ff04c86d6ee58dbb1a4211240b076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5080368de43dbc58c172b8123367ea0309c26076e936df44bec8889b02e5490e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee3a74c47a533053bf4a114c2cbe43301a7efa1020ee8a4bf05ca56a1304aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aeb827718d3195ce00bc7f3d082199eac4789e7127ba40e79718e97b19fbd75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8154382bbd3c1ab34884c7c3af444f98a00ba31e9c9e04e026515e0bc75433aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `657d117965bc150854cd22dce7599f6e28a21211335e6cc09edfa3653d1af211`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `392edb35cbbffddc397dc7348e35f156e05a133851c745621c6cc58566e5da86`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e409b799deeda7d9a156f08e869433ccbf429facb231c3a3375c32dcca45ec9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a1e99d399ace8140048ae5b5df908821c01879241cf58f8c9a35e4ea18b7904`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `004b1facdc9e724c180afbf6194b9218047cb37fad151a4b022605d31e20eb76`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2735673a248777021a6fb6719cc3e098962d0087dad6c89e0b71cdd4c31ea23`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8d49ffcbabe247bf4458d0eb782e6187e5e051ad3bb40fff2c1382cbe244adc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3e2f50ccdc57304f42b5061c8dcf27007fc45394bd0e4db0b82ffb5e5987bd3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddfdeb6f9ea04abc2e07b30a7921b97b078e0266fc87a95ab050ec1180759bc8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d34b3e096dd09f59d49ea55e01e75ea14f6330b91fcfc93cdf4fa0de21ddce0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9774a9ab810a8a53790a23e716d0b2b6eb54b6bac52771a0de962c4163088f8d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2104102d2a4be8042781bde733186e60a3baf5ee262cdba1a74a9fb4285a590`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5688c6c350feae0adacbe30059bf3931794c78a9e7e1d8156386e53356a2fe9e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31a096dbf798aaf2925279713db3c5cc20144e48164e5aa790501c7a757c80ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f24c14b76bcfa66c61208cfa5f5a988c2496354575fea63f2de0c72a8da488c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b1fa73bb73714d1adc9269e85558909387c31b024073aef145ba00d82e1943b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf427b84d6dc025ad02263e46a72950e265f1072bdd60b6903320ac205f5f7e9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce280451ea86aa547a820fd4dae2fcb170c0ef16531fc749f0d5f26d43823e0b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d577de9d476a58c3b854cd225eb633f385db75a4548d71648f38c7c6af4402ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0f0ae6dff3a24f0a6f7d7598cb8d2ec98ec82191aa54ae611044dbb89219b67`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9089c5c785f23f923ebbb97ad47351a1e520f2999770a42c0e665a594bda0ac5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02da364288de4f32faad187c91f7e8ff2bf0fcc97ae0663f94357947363ec2d9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7c9920269e93e78c7e9ef839edcf44759d3931aeffb56c46bc1c8ca664d0a41`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78272573240580724d275afbcf03021637f633a5b9e194d0272c74b1fd3faeac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ffc750fb9b8f29de4b7b280f449c54e4417f0a96a40b629845867303e07b3ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1e5fc07ae1876eff969f3e936ab19ca2430594906fb3f3e6e6bd05529ca0570`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `584a0c3321068f4a3a600b9d4236a1381cbfa2881fe9489892ca8155f64030a9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca75d7995e4a0753144db247d926089af37a5443eb03b2e5b7242f9866c8fd75`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfa1eb6c496ce12c86d206acffd206438ae9c7e0d66530f1b69ac66d3a31a2ab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c2cc12966c50d7757cd0ec887b62778016510c1954f5e15abbf6962c4092782`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88bd4ad15c61097c4b42f27934a60197bbc05341f67015ebf7df3b912bc2d841`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36103e76ae5eee884dbc279e1a9f32c0a9d78de518538c22bfae1376c377938b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6dcce84ad7ef4ef880587f0d90b605d5b71098fe0239040e0744a6f36cc2d22e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4db3f45b74201dae6aa4e18f7e18ada7e51b47a9d528016e95d51c89e41a2e51`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4e3776703030ce872a2fc1571606a13a48dc2bd90599755d21837f66ead879f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06a0fa17a99d68687134cf4e5b04fc07fa7307655777cfe287781274f15b3c76`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a42a930b4f23cbe82c20926a8e62b6fc57e476e7386a6df52f9d8f8bd036260c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a875d34399434c2d39de311259f00da8e6675ec4a9a7ecfe66d3b0ab864269c5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3cd5e052ce03318e5babb2a649b7362ce50568c83ded66674a6146180f97c8c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ec59048c1ed45dac91de6d7c322bf043ecfcb0a95b122fb8814f20182d4e726`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27cda59f09a19712fedd8f5a31a981af26770ae05e857f5aae3acd5dec2cd610`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c93bedf2e31ddb154e7dcbdd704cca01b53f3249d83e7fee2a87d94518066ec2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26c94941219155c5df1fd719107f1d56a8a160d6de1bbf5179ed87becaa093e8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8dc4da039bd1028aa71d40ec87484ae65492711a83852ff02aea3d2757bf1a60`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9308dadf7b1c9b4161f711246e762bf4f4bb37dbcfbc7be329b72833a052655d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bd999233007f488a4b144878f1a94d237ae54f5a2b1105af4f7cd6b82bdee24`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50b1ec77799edb00a38d3a76edde122cf47aafec89e78663fb24eb54a09fbed5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e15028220ba33b5580ce99475196fa947a28a66eb852c5f0efe08f670a5073a`.

I checked Go 1.27.0's implementation in `src/slices/sort.go`. It panics with the registered string on an empty slice, initializes the accumulator from the first element, and folds the typed `max` operation over the rest. The Lean theorem specializes to ints and establishes that the result is a member no less than any other member. Go's floating-point ordering and special values are outside this scope.

I ran `go run difftest/slices/max/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched the sorting oracle and exact panic message on eight boundaries and 20,000 samples per seed 17, 2718, and 65537. I ran the shared reviewer control, `go run coverage/packages/slices/controls/Extrema/main.go`. Seeding the fold with zero gives 0 for [-8, -3, -12], where Go returns -3. The control also checks the exact empty-input panic string.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
