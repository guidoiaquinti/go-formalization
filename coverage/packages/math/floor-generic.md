# Independent review of `math.floor`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FloorCeil.lean) · [Comparison](../../../difftest/math/floor-ceil/check.go)

Evidence SHA-256: `648eee929c155b935637b584c8d39d8278dbddb59733a911a4aa5b08cb60828c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e30190de9044b192e43f04e06df1d8da565ce110d0dd1f69eae6e04d91a459b2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e761b1fecbb80840931049d8b830ddee71da6ee718c38f73c61c0b3df95c621e`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `1f9def7a569830d675e66a80e21e48209fd397e77a0ff00d013637dc0df1661b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1058d789b374ad074953efac6aec31bad28843308ec6740ab47e37b0e7f5e313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5c9ebf31754f83ff1b8d28f46db4da8ff44fbce3e4a61e08d32e61e26b1fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b8f79958aad1da319bd02133a7ce29a4fb16a41ced15af93e065ba4a3940d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8edaf186ed1fc8bfe054034155d79af090a7388d0f623e1a26853e79d7b61572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0a75528c04fdc2a71656a70cb3cffee2211e9c15478d49d417d703878f0a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2b7180ecfeccccfa96dca1e5cf76dc453954dbac7fa104c583068878d57805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44377fb43f0ab3faa61ea8304ffdaf6f7bc29cd7839f6e0b4014a6f9f48a85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105faf160f026e30675d53f365ac7de96bc334875586708f631b63866d237a18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3927bc53f1ce3d2a145f02d36d35124673ed593b3edba57fad41d93e686a3962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b58aae1e916e409d4e570dbee542478729360631ca39f61ec8a75326d5ca3f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b06765144199f393ad175a8b8a34f107ce8c5b7e8cfa1e304f8c1d15315512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fc08afbe56cf1d54e72b03e49ca3139c8d7a96b166cb5186f7f3b8594fdb28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `479e3ec732f4664eac51ef6840c25833de647b250857d98044761580fc8c147f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1411f838c949239e4c1756e870b1a3a88acafd8ddc4b1bf96aad4dbde0c8dfe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c699ec909b74122eb37763784c5a8739a61b4782eefe5eafa3011da7a0227a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097c3e4740ccf1c2b754a37aeaea98a1a417349c25a72f27acceeb8c4cbd23ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c17fe35bd12ceec488ce2f826400942ea64392a57fd0559a561f610e5b0a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a66c5dea370e53d84ac893b5ce71abd1fbd1748fe460ffbe2aeb7e2ee73c337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0000e49eec78eb4c6f186104ae21e09b333c369f9e4e855d0e5b0becac21a2b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea3c16fcfbdfbf61fca32ba63b561f484ef4762fbc9906a57561a413d495ee8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec5ce2cfedeb2a9ebb21e52344b2fa009ba069ae1a875dd37f5467d9c6c11f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067d4510f0af211a97aa5a849f3e85edb1a3647bd095fd0e48dfe1602f545bfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c272c4957be2290f754fdddfcef1e84cb359c3ee02893c25a3775f498c18944e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d893554b20e5b68151f2f1532926870659528d09099947d6163cf6fc149df5a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda638ed5eaa0004639dcbc89586772c799f74ce86423907cba5044ff644d8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6d2f3ad918a8e67951622b0683eef645de22b21b046a219f2105cf395a488a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab7f88b549e699f1a91cb320c3be36ebe10657c4a12444751bf9659bcf32010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f87651719ec4fc1885798c064ce795313d83a626244799acf6f0151347df119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa4443e120a95f8e938f7a7fa5d6be5d4b22985cc159d3a78c477a1f75f6aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b9ccfbc10a75f5534d80d72cc743975a6c51fa404f1d3f3850d5d9cf7ea6833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2afa9e79130cbbf0d2b5917519572d2940385dae9cd105983d5573f1f04dcbf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbfcd96c513de21d01d007c49c0557277cad8b29401b0545f01e92b240d58d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105670cad749451d70a350d1f5625177ea714d3cc8898eaf90b362b968a00ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c367dc861b80bf52ffd72a0a00eeda60670f7255c7297ddc713dcd4abd3062d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be4ac96337edf4a8e5f768bcd7d7008983eb1c11eb1c97896952f1425240c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f5822ce72bf87c2cc5b5ddbcf4e3bc9104754e4f1e3fed7527797befaf2b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9c1ef5b4e0b712e74e9bfa266e13f8710eec0ceafd47ff35249e51eeb10db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca1034f10cc9bf14a35fc4a02b77c0cc6970840a3a5e8fb94fc714e0ca2d26f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f845f5d0a2ae820fbc3cce4dbcde9b305e43c4055fdefb2c64da0f80161eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfac181de1dacf9076688068ca30a55a0cbef135b2d27f8d6c2f87258079e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c930ed65105ee2882fff9fb6d3babdc990773e8faba8b2a3ab371af24f4dcde1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbce06252bb4b87ae3a16c3308211df8b180cc56f39c24abdd372e184a14b08b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97403ef002110bf751e57ad425874b9dee88943358c5c22275dce1d6980488ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97b157b47f69328e72ad8a1c09968c5a8b6b94bb2f61320c4a9344819148962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b8232ca339ad015effa943f185c2c8f697270f903699e33359e38ff947423d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27b196b55bcf91c55259ac4ebf75c60c3610a77d38b6aedde0f249c7487b3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df7adaa1d26cc32492616e1ddacf4ad9dc3cfa96f1d4bcdc184e8a132926509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4273340d2991e9ee8c2a61322127494c5a0a20edcaaba0b8eeb35f2f03b1057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3033ee7ffa833ae326a6839d15ec9cc862c331381e8891a22b55b00a72f6330c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d3300f7ed93013691fe947279b382fee5f62d52b901f7cdc1575db76cf5f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7e6e0ac6ad33f56d60c751a37b9c1e56cbcc494dbccf124ea704564df47c6b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6687f8a3b922a9f8fe7114aa1dac8f8ac8f8fe45a2e05c2ed0c8f9622008f10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e3edc7484008a6a375aabaea35f6c5d2541f4c2e1704e790e76134ec54cdb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6dc7698c8d53088ee70644fe35bde5a02a19aee8baedcc8cb44e5e90961d4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f08d413f9c69e048ebe13c17e3abc0234c33e000a730558b006b9bff92fd790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6917024365b477997c0afae2b5ceceb131d837dc2c918322a9da84b9612042d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfa5debe4f7e2c4856c8865e75fc771b8272f3f854bd98c4df06a21b70c502e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c84d14ca5c54e6c4c3613b5543f7279e17f9f90c248493e22985d762da6a50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed62e42d36d4d17a8bbe0ebeef9203f34515179d436aa7fe49856e13f2bd2531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35823931b5fffcd04f4fae7e25452eb902411aa31b45962da38b29393880c4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c91819c031497a3c24f25ac2bb1964c7efce29da6900bbf0e5ed2b2c96329ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ab262a206904e835b9d3ef397e5e042c5c433988677e1f5de55b50da0a8c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caab7e9e1dbf4441c3a87fe4b3867469e2f312313671efeaaa3d80edd0102642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ed91d56eae5aef78a70ba1a79d0768af2934ca933b77a2671c9b61d79e56f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0105a1ba05ab32114df81a61ec4126fe73c89577b01ee2cc9adfba715cfe4d91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccaf5c3c1ed08a0c2e834c89c2c88f046e15d907008220fdcbc77e9b3ada5209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d51758f248bb75c7ea76cfb4bb12e9acc113dcbc918f5856b7236b9a20783fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5abcbcd906ee5df9d0605c787cad14b21c56dc65414b0ff5ca484498850f10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc5e283c73fc5a372122d3e9b469c4fb9233bcaaf24bccd68e577da1e7e7179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47fd6ec94bbfeee7c68a82e47e914112d3c49fac40a995f9ca39efec79fb84cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9902280b46f8c95e45397bb03f38ac82e746e4cecb0a431c059b4fe4a71353c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `679cf841223be2868d1c22cec21e9520a85815bae903fdfa0774247dc4bef129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e73f26e814abcdb591829237d61c34810b4c0d27691d9345eb5b4c1c398aab6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f1baa338defdc3445f7a88bc24b9d37c34c62720b8cbb1e7f66cbde176489f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7bebb3e1be4dae3a3a3105798a792581d01890e6c7a6b52ab3b645f1c20394`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91143d594b3bec4a5ae5a28f58129c6d7fa589b6a7f9a7e84f811481734b3f16`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a922dd7fc42ab020435212f754ee18e217f92fc102dcb246550864a391f6dc87`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e32518cb91055fb521446ac36a51bf2e3bd7d6e9b77a9ed203ce530342454294`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `253cab93eb359299a18728cb368fd31d4863ff1f0e2f5e4c1bceac817e4c6828`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4f22f44ad640ddbe3e18e42f3582669cd62dda0f67d14ac0fbffa75449d7815`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a61883e870620c602f71bd1140de608d1dde03a9b3ce40a5daaf81007844d68b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f75b4497b157a2ae2265963bb47204552ffd8bbedad0d37c3fa3a6d30e86389`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ccc67716219f1f9e3fe5998604c44861221305aed47a57ca9d902a55de2c6d6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `215340f714fe91b1f0a5ae61ae1c1ebd704f8aa22f3fa37f748330ca1ff08521`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a7ab25905841846a6e9f238e307d1c650e6d7b0cc68dcc17487ac8ec8493f7e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48fc0f6a5effe7e191d1396a49a5495404d61c14c1f47cd4d36af619322d5b51`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a2f764a1f16b7939f64d36c2337d132592ab4c9e6992de759fd7d8b1622112a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `036ef569ac01e9852debe75e2f2509b58bced6405c59289967925cbf1f9cfe20`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec49ddaa98d933db7f3bfe997ee188e2045f462bdef51b20de11e98ee1583d45`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14d4e15b0a1ec320f819a7946e2366fcc00d105da1cb53ed83b4cdc22152f614`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be8c430f89d98cba9727e71af481576dc77632df05884b127a7813f726eecad9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb74f3bdc4960df88758150fdf027fbe8312ed494f7dc91ee08125174442094d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b77e83cb665e271928342aaf00dd575100bfbbb5f56c22c44b4ebdfef1698107`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e06f53d1a9be57942f844a5035a77e6217f59c12a16b2b9ef039851215a19fc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c573954e2ad11bc0f0fcc40bd61fff5957df9521d9fa9e94fd55f629d58cde9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b345327d12bc5c4964e5e9c27ae39ee4b247456f45b886a96f0e06c6f5091488`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e972c46bb9833fdd3227fe1f5b55eb3ce112586a7ff69f4d36982616a448aab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7694538b7d3b3f36acc9762fbe395e5ef69912fb517383fac21bd0fd9655c37a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d37869a6af5e97c6bb2481c0e1b0539a708814985bd27298d3433c7c482016e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d28989d8563e2d05bc03a9f03095dcd8e1300f45ee2dff145906dc3e7a490302`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5811a448610e9a8dc550c05254d60eac8682e3da4b333931f3c13aa1af10da6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47fe07997ba35822a09edd284f2174d129885092cf280afcffa419307ce6d3e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b665e12f33f818b697f286c0136e5bc575672b0347c22a409084154fd2fff24`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `698237e2a4a787b43c8916bad3770ecc17e5cfb9ae4cb9bc876592a94158a33a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `004775426912c571387df81b033e29d12bd2d9a54aeadc80df17884b2019d5aa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb1a06593b7e15212082acea45c8448643f675566174ece032be25524c9433cb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd8324c3c4bbf512e515f7d148ee7c5b1d544c761f66f2261d47a5882b668c29`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b379785da4b8b97091277fd4d21078999986187eb2021211b6cf55025ab0b28`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae4f672c9ffac271903d16a5b6087d14ef043d911dd47d3a7831315373452648`.

The private floor helper returns signed zeros, infinities and NaNs before running Modf. For negative finite inputs with a nonzero fraction it increases the integer magnitude by one before restoring the sign. The Lean theorem verifies the corresponding encoded truncation and conditional unit increment, including carries into the next exponent. The theorem concerns the binary64 word formula. The mathematical floor relationship is checked independently with exact rational arithmetic in the Go comparison. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/floor.go#L21-L33)

Go 1.27.0 and Lean agreed on 94 boundary words and 60,000 samples with seeds 17, 2718, and 65537 on darwin/arm64. The same-package fixture invokes the private helper directly. It compares exact non-NaN words and compares NaNs by class. Run `go run difftest/math/floor-ceil/check.go` after building the registered Lean driver.

The shared control passed eleven fixtures. Using truncation as floor failed three, including the smallest negative subnormal, whose floor is -1. Erasing the sign of zero failed one. Run `go run difftest/math/floor-ceil/review-control/main.go`. [Reviewer control](../../../difftest/math/floor-ceil/review-control/main.go)
