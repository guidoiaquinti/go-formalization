# Independent review of `math.min`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Min.lean) · [Comparison](../../../difftest/math/min-generic/check.go)

Evidence SHA-256: `a76d8cc5b74febf28dbe8116c2a33117943f7bc92ae209ae15d82ef4c258e543`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b9ca35de077e0aed772912796defba67f92a659ceec8c77cc8e4b178e023a4e5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b5428985a898f10d2762c9841ab6e7b00414227bdfeb7fe00a76361ded49d3f9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5cf380f4ede9d7ce72a75a3160563eaab0cd793adc0689741806218ca2718690`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `afcfa1bd81f4d473bf415e6bfda540daa42ad0125abb900cb476658850d475a3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7cbb7177d08b0f6be4c6eebfb0a980aa79b306df22618afc80809ca35131547`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `20fe788bcf1a76d779c7187015b7b4ccb8897b7d35a093db8346e3d9a268dc35`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8eb9271be118acf76c91837b15bb647f5d95d38227566b5be4018fe688fe7bc3`.

I independently replayed 576 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree. Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed within the recorded scope. The registered control passed its distinguishing fixtures. Previous digest `11c314c9a4d2cb87760637aef8fbe45065272f33e590635e5156c1cacdda70ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1cc1639796638d4dd920ec563b8ed59d7794c3d36166ea902a81a3c7ed0fa33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6e2c19ef3e0416953dc57c5ebf4faea524e5026f7448ed4113c06151982034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b11eed393d734454c2c7179d0c42058d66545449db580704954a8a2bc86c865c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efddca69fec58ff57e78f4ce94477fee188a59b82b6ab44ecbba33037d7166d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `868a686bb328cac053053006dd217cc1d79e38091a7ab818156ab1f9f62258bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca94e02758912d60ce64127f738ee406ec5fc736c4c620df478ebbdc743a4319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdeca4ba6eeed5fb636fa021a750f4b3e1275585114c76b0feabe8c7f8b53252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d94ad1e0a83aca26ccc540c3fadca65f404149945930c95f843c48544b0742f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abb30e7bdaae22a873e90ecffa75384b03334def369d219aa8dd45109922d6cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff3ff66a7d7c78155f19dbcb53c31ab183699c2cedba9b6ae79c91e2f1402311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4877abc32aa904596870d340769254740e06108b2cf2320ad65f7127a97b2e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6bfe3dcb7a0d8a82ea65c957a31e459cdb9eae3ddbb696b95b4207400193c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f9582c75f3cbda53781615fcf11f535268f6841cc1e946f5a3fffe245ebffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c070b4b41ad365f785db8e06ae24c381cdd17105e170f43b6026ecd3d57ac2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e05e86b3e80d9b8b29b5295d45e609058534921e398100d86f1bb6d9b193ecfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f5bde495c582f56213f007a2d2f1e4f62c8d9570ce8883eb21570de20c1f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a47ae5b2dc713d99edbc854a2c90a9a962ccb5ee165a8db53301f8fe2776f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a78bfdab24dfa1646b5f69d7e24ddc12fa66bef771a0e96b6a26b267658e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `439bc6ab00a46468f4627e33e4aa001d12c04814dc51a2cb9ebe7aad82c26483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3769b9648e11992aea3be3b97611b21ee52f5bb391408b35103d4372eabafc59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2feb29d7d37f18709f9f6e62b4fe62f5936a95423ece38baf3d0d42df496e37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c4196cd1965685564702db162863eaf473d6204891f5090f80337355549685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd3dc13a243adf4e98c9e5aae735afe7f32b570962c498c730b61d45259f9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c868e74269b9b8e25a25922631a23abde29614c00e9ab1103a06a087d386aed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b86a7fc2196ae7e12f2e6c0e18d192c462dda6cec952f630966777a5389c4926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3fe6c8d72291f0fcb3a91c578af38056f828e35259dd68986ca16fd5b16cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ebc4c959c9c0ddfdb9833e024a3e6a45186da7913688b146aff9dfe33eb9cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12328eea576924cacd212412315fba375f9c8a72fb89513cf2e34d29e6a7839d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c58bd5f5243eab1888cff91341337af7abc3e5c3ec2e96b36aec9d1cc9a25b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b645ce419299edc2e5bfe45c695d506892187983c8f7bc3a52b3b4beb6a576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db291ca5a49042614149622de5b9d2f6a06b55ca50acbb5274acc7565b6a1a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae34ef8e1cce9226db25eecf0abf02091d2b3ba2020f02e09d0bc34ec246b22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd0cbb666bc25e08e6c47e2d7da0c570c6af25b125fca064e2c85fd93f54ef8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b13e99d4ade1ff9438b7387dcabb9e48cef40b4ae5cfd5263b1636c383a555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aed160e7d8fae28a95527f5ae5dc1e1302deb36da54d70eaa3102585145a877e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50aa9d64d01c5847c0d22ed3c499efbe5ca7e10fed2d487f9df3dd10c220e71e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4601f64494442ed80ee8af84eda8f0db3352052fd5eef8881c7f713641f9a153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1ab495ec22ea4381c316fd3c483f3becf3f63bdb2f488b48d9237836cc31d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `193bd7488538eac09e7aea082dc5a26e395077665fe6b36fa69366813bd26a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8821f4ae969f9f6105a261d553aff6c0f6e6d4829c903f4572f23992adb45afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170e76207e937563480af8a0ae01c05b686461c7e7c8eb4632cdb7b0c7a3c270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a0885ffb80ac371163df7d04eb29a6f72dc1705da9feefb6ed86e8e5120cc63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e336154ff523212edd78e9eb3e9478dfabcf3f6ee78cab1c150a4a26d2a42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0c527fa96b81df9296fa213e94b3e7c19e22b2e571a6636fae2e40330eb1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063d569bcbe5907a9b342a0e59c2544a7a30c8947dbee44bfeb34fe6234b29a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b1563e3f87210897f4e375592b30e97051f34e01dbc1f517059e2cce9970328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c50324fe02fc45659cfa63faeff49d382adfca951cd73bb35c64c80202eb603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c271367f3bd012ac325905a6edab048c69b9ed99db0803c3b9928e93a54c8487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecc6690247e9977044915c228ca2a5cb92746825c0d73736e7d6e1bb8bee105f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201760baae5d2818a2cc59ec137a0e0868c5b9a532a484be4c00a2c556863a65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1368a8300d8ea4cad165e8fca55aa0fd90e561676b0ae24c899fbcba0903c029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83d35af03ac8b270696f22408c8218db80c625d2894c576398854c3a48c85cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1156f1a2188e1413de412475e06103b90cc47f61cd597e6ad175cb06b216df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d848e94b964b3e84ca046ec4dfb37b47888120689712ecce2c81c2e24d3fdd4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6928b0a55e747a04f290581db26adde856ed30a125bdf9e783eeb291c2a2893c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b71014674f10114bad389da8fa7c9e8d306b8d45e89cbddf1b438bff4c47b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a00e9351c6dd692dd5c47110044bd646d524ed798e33a3f9ecc1d10f1ab4000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db175d0c8a122626e1dca48dba6f8622c2f9fb7e66d0dc015fcd3c9800f10602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f515bb8b65f776eb24061d215d284422482177ad473f56920e45dd35458508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d1871e178bf3585335fa1d60eeaebebac74f5993cb60726e2cb5a907efd1a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c5f89152083c0268699721d0c3f9dd436cbcd9cf71c0d1e475293812c775a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f485148b5b6e56a8340bb456d892c50cb08c173bb4b91be822165cf7d1c6b41b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a5c578dfbe5dcf6163e5b579f227f02a9595d51d2ff067a2d9a1efc8d1cf74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c38a2fa7d79e978066686a0c99cca4d26187cd1e33645c4f4de528b5df5e11a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f38f33ba7731c8447a2831d3d88dfe27384a218b9f0c823206fd84b06ed49f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60be15bc5736573ce5c9c32bf3e0202c7a2fd2ae4c5bcf74941c223fddd1f31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5325e5e171530dd3091b01c1d2a9028aae4e3afa7afe30d36a2e874e34e5d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c74faa6192610bc16d98d8b85d6eaeca9bb3dbc5b3516336cbf3419fa29f256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae856a7fae68e78f0e2dba60d69a857ec2c34629aee7b24c86242e35bc5d57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b46334d703adffbdc3ac9de35d35869d0d53679e443534c13443f5db32fd12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5eb6a69a9d4064a15b34b3a9dc8e118ec8a9e3b8f2c2c3a8d01f1195235212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3851e5dff04940a2e7502b7f135e580bb31f3dc3a1e70a0f3aac3eb491700910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d585f3ae2ef3860d655bc4c91e59f738245d5b7f0d743c3dabe6cc8809dbda05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba9e627abdea71efed52324f5bcbb537782bdf3d9c10ca7ef3c825e6df5a474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7217f654e4c30aadec8e47f40f16e23c06ca93b6540bcee99c90466438d475`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3905fbacd1bbf1dfba0933cf1bc4e0dba738a024ffbb27327019a046a44740d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaf662473356c87087bf66dac283afa648050f1aec8a1dc0539d811b01d9227a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b4003617413546d7a7e3619cb59abb0bac1c08ad9ed8621ae0aeffded335db4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2aadb0e932bcd31fb331eeb1c576fad39e8e1e0e908b0d90602514b4f0935f57`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9461856d677250bc6322e2d2543aac3fc7cdfbeb53d3a0a21cb6c926e3551ae1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59f75402858ce0b850d8b939b5a808e7d7372cd40ca5e57b5a90438c41701a1b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbfeec5eef00eda435d03bc30951d2e439e0faa158a36a57e94e6b5928326a4d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8df24513b1f0703e1ee8117715c2c35301648378bb8b094a6147965c0d6b8255`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc4ffd831b52956b36d9bb461fb166f20fac597a809498601cc504ad3aa227ea`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `765c71e736af6fa365c4c8e4cbb1a7499cfa90ad31abaafcb80ffca60f7b47ff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbfe8680d46fe64cc8faa24ed2645874e118356544ef7e7beb83a496b35352ca`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `064eade562c15fc9ec9828538bf23d951ac13f316dd707f4fadcc6a445ac6ac8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d2f4ec6553417f946aea7f8e27fc9858f2ea7e35d6f85086af327c7d8cb9a96`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21fd9c378589462079e0ba5f0ad90783e54bd28e58db90808347451969daeee2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bc86bd3536d54db05082f2be80ae4651101fe357e7a4e4ce0863b7ca2d9d3f6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f1364928e5c63c17686987c941fb9c14406352b6d048976f00b6e46e7027c80`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfaf9e48725275c1a4666cc279b1b0225e53fbf0d883825f1a98167ee9665726`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e187c886dbdb38bc2d4e73baa9a440ab53a27fe0b0579fc10674be0655082750`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28faf13bffa584e70b160c0cc373c3df76f1e8933ef2f03402cdeac24cf7c502`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be6f1377bd57beeba5a08e78abd512a9ddb96e1e843bd39573ba0b6a10fe138c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `774c9d84643e73b0b51fdee654620b0c33c1f2751db6097322fc60b650121c6a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `978dc1103b5133a575582108156446736e4fd44edbd42875039c68768e8193b7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa2dd76fae8347abe79dca74281f44d11353569ee02bfe19277cee6280682215`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbfecdba8273e45a2a3c717085db46c257979013f17cab6c7d413c4017b76a3d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c01ce42e7463a4d2dc9681b05850727bf8bcab8e5711bcf46bfbb928c5090a54`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bbff73b1c0f9f18117be8006cf7df44e009add0a439ee6f1efb9c79383a5ee4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d8fc9ef1d486c63f8e4566657a1dde12c300c3edf4e5287ee0db0fe6a480e7e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89acd6a3098265a2ee8901b8eedf2b85814726fc20645ef00a54a4d276d1ff0f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a68c664b1a4ef9a11ad87466eb959c43b1b94918bf5c271b8f222939343b18b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcf57935e883f28e5815ffcb6ae746c3f0ff42dda0fa63270c99770445df96ae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3d9d737e4ed8e2379575057169bcde6400ef634ec68cb2c43bd32821f32931c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49f2830d3800c2985bb192367908f20497f3e0162991587de746dc65ae3200c7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea8399dc5d0ffb5e6c2eafa00abcac96302695aadc83bf5091f96193573fa56b`.

I checked Go 1.27.0's private `min` implementation in `src/math/dim.go` and the NaN word in `src/math/bits.go`. Negative infinity takes precedence over NaN in either argument. A remaining NaN yields the canonical 0x7ff8000000000001 word. If both operands compare equal to zero, the result has a negative sign if either operand does. Other inputs use the numerical less-than comparison. The Lean theorem characterizes the same order by reversing negative magnitudes and putting negative zero immediately before positive zero.

I ran the normalized replay containing `go run difftest/math/min-generic/check.go` on Go 1.27.0, darwin/arm64. Its in-package overlay calls the private helper and observes all result bits. Go and Lean matched the order-key oracle on 576 boundary pairs and 20,000 inputs per seed 17, 2718, and 65537.

I ran `go run difftest/math/min-generic/review/main.go`. All eight exact-word fixtures passed. Checking NaN first fails both argument orders of the NaN and negative-infinity pair. Returning the left operand on equality produces positive zero for (+0, -0), where Go returns negative zero.
