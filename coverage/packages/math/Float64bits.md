# Independent review of `math.Float64bits`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Float64Bits.lean) · [Comparison](../../../difftest/math/float64bits/check.go)

Evidence SHA-256: `2f5d06720e74d7f98671466cbf9763a7afd97f820c60031c33aef74859d96f24`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ec0613e4cc7ad3b367235e22cc3d790fcbfe724e37eb8eb29cedfe14e94b3f4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1825a27ac94c159c06cebf812c9181990210ccf5d6ebb494e655806d2cf43bf6`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b2e1ccbdc9bcfa3f459955399083eaa19c769976bba961d58ffa419b2499b13a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5538866e1549fb97794d70e2a738096206dfb3e577ea44a6e138fd86d6e1bd37`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b75705477f715df999d2c2ce7e87fcdd6ee3123d8ba100471cf1c4757aa943d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50856410444dd057cea92f25151cc549ee13eef35c17db762abb185f6b5ec38c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f560665949fc9ee9b6ea03349ee3baced81563e2ffee5acaad65c8a999519ea4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `43b09171a1b3bff4701d85fcb3f1b1e0033b356cce9839bdb5ed58bd2a2c51a8`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `d35f064695db529366fd27a71ddfa044adb8d89e1791b4b374767181b241e059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63cfbdf427c70aa070add1daa51b7577b604dddc0f53f5fc90fafe85b05a143f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d25a4d2595ffb8db063c942034ad8af895ab5e0bd21e8ab52feb25330845158b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93420b6f5bd4d432413fdcc6b98a3787898f0608c5acc6689400c4aa434bf597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01027144ba7ebf36ddcb6a4d606d5aa1b337e9ef4bcccf138139a71a74cdbe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f373d72f907f1a7536138ae8a2e92ff82a3b30c28ca8ca60d31a5daf44e9dd82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20b393628c6061f85785042dccd15a82e9b9002d3f33ec23fca64ad6572bc8c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3993d99f9c3908efa695b77350832474ab93489eb48d7db19b3db4121700c2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d09c905ca92264bc483bc6630d3557991137844b37974bcd3374e36bf82817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d65be49257e04946be1fabbed407952237d701f78f5848d6da24f11f2a97171c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163555d331226f9e4a669e6dcf5ea6d11d98671cd5f0bfc7936ef30073fa036d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ebe971b00f5c7c3d06d9adfae987befb4ffb189620ceff092d5e0272c160a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8c5318a169f675a0af52f5f8ef2043bb14fbeeb6bc772b0b72495bd44bbb1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527d93047494dbe338bbf61c90d5c3b0a6acf23e3f0b7dce34c37d3aa76d34e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5bd616724cb4f55c2c2b13613c0a4bec3a9cd5f9e643fc27165e53bdecee20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8887e265656c6a54acc3b8be78c07e7f73544a33a356526437dbdae95c5be3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951b20bff19bd4be03f3952f6d558d1ba70d0c60467dd3041b94e8370107a6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a44071d47513d1dd7c1654dd697a1f81340f8cc19446a0cc9f2cd3529211ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a80bca34e29053b7300bc619325366e08c0abb115af996d4a147a73287a713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ca857769c662fb8c5b702c6fe171eabe759c91e57dc7d73d51897985f13ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c53c79c6e5e31a3e75394c43528d061636fa86b4409edfc6163980542119f412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0ce394c948b3181d9327dbcb62f270eced85309c5efc7a34720ad259c7518b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020b73dda4b4cab4a12e6aeabe556c213fea68b47f48501a983d4a86577aaacc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `958da284ed46720f7455a6d42616a964945a5b1be662eb1c1f4d6de93e102dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c273016ea3a47cb38a92202b3a35175e04d339af261c02a74c2f9eeb64662700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4310f640aa85f3b7b90d4a02ef07df62e25cb7e6f84dcd93ea21f955c2c5bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4916051a319897c87693fa14403235d5927431f6a87e732997c8af8b106759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8b33a171b391ac82505179752c42000ad5c4d9974becf7d8e82d3b76026244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ad17dd57d9c13e48d5c86bcc783b0f97701317b45808c770815234b8c371cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39651937afff4dc104948dfeedb5cb036230c1b367abe4ebef26a4596b9ed52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104bd375e3d9b39707fd61040cb9165d853c7b17e559293f233b1cd18c4bb1a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b78b33fa590bed54c545b937883f56a91f770f37dcec6c3c89ec6dc7aac9e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3791d4a028d532a885672dc3cbfdab20a08eb7bb126e6ae161f50a4f6a1398aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14117af0a8993c1133587f68a997ccefeabac1441e29159fde628f2845adf77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84a1d96db335b41be62e55259ce1d8a92180733c486c98936b22d90f6b0b0f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c2b63336f3abdcaeba839170698ef043fe852674b2be18bbdc72d21bdb6d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4ad93e874c5d455b9dfb2bb8e87684102057b8d3f58490e44b0e513c944558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faba7c0d4efe0295de1e029df4a1e52cebfc755fdf4c28a3d981d71bca44426d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46465d8cc7e7a741b2f9d23fc23bc0d0b24e04254e20d28beec6c6dafb86a6a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e1867cfe75a973112286435e2877715e30e6ba96754ae77a549f178e1cfae4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b172a1d3eb2fcef42a6483149a1ce3bd65d150881c153e0ce65b86851a0e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19efd6a92ee6877f512f04be26a33e0fe409361b53b4214515b50f241fb8fbd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65001f6a071310a1e3ab7a78fddfa2dc66873974585fa2829282b896e62d08dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5051aee276f451e63c00b45f10e6cfa3d114c6c83f283cf608ef9bb3f23f11d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e04276e6e65c367d9b6d862979b97c082b3394170c5fa70a65301a740d2d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f041ffc4334dd05b3124ba6f93a0507208653c3b8aefa69279bdcba646606a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba466cc1eece35cd4931d6e1e60274ba89769351ef6da3f522ccf544db932bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3a53fc446f4afff9ece4e6d8a494b5275306be23760c276df82e879bfe38e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c74fcae57536dd4f81d9194bcd4c738f715aea44f7c60fe369b3b47bfa3e8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eac705422c25b7b49cd18929c77c897b7b0027eff8216266f827b9a4b3e9a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3117c1ccf8d7b318f76d9b21ca8cec4f2bbeded03167bc4201337c4d24f903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e0febc9d361c49c7641afea2e23848a69fd149d7d29c913e1458a465f908c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f697647095c013a871a9175c6ea5a25a4aff37e226c373cc11b83e8e7dcbe352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6958293d9a9c407ffbfb769a2f05af6c4d87c07f6d6302302a467f5b0cc3d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e2cb6d3d821964636906f17969e34faa1b2873c8df37a6efed77a67080a422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5758cb9b9ae4ba7ddc7f056a7647e92f774d0326a766e879cae8f093bdbf4c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba7fd8b5bb2b3d3578873cbad8f7027d5cc5894573f030623fc07a730557e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb0296ff46bcde4941c98d5d8fac48c650c155d8268107da60074eeb88c3ec72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e37351938c65ca02928d3c3165e758885366eb3455bb72b878d5440c5ecd6dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bfab57e046b2b12010c2760a6d7e7807a5012db4c5ce6b0a206321f3803c24a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10990f93f52b2984cc2faa267e132de950cb8fe2cfd74b812aa5bb39cce4c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a150b3fdacb5a126cdea3255323c496f52ae4e995736cf00d605ce22dc43ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73eec2a87b34327f81beec64912ee5af7b42b4b740699696149e2092581c5538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80e0456c7b0dfe191799caf291e20a85f3e86359ceb09a3ecf8e650b3da00918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a427f1314ee46746da0ad55875c8e504776f749c71b881752609f04ba140f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36ae99b6b950fc15ee07a7973007d4a0471a7afc85675a497ebade4b15a5951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfd4d2d3e04d1831d927bfa9fc7604d5fb2c356ca0195296cc384eeafdd6b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d5e8a891c075a9aa537886150ccff89abc119d744949d7675a64b9f0c8f226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be519a3ea3414ca49f5c9634948664605e497de150da059dd6c1d1fc1c99b9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d9931a9f3fbdb18dc69929d803078f07931c68df579f6cd98e1ad77a3a1607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd98451505c5dce3a725e49032547710048bc5d46c94177e7bcfc18606117068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7d4d4acffbebe416d3a69fb0091f1abaae214a6e7ed900c375038973f627e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2245ca7964db4248e550699eb491a03415896330968d83d099f453a834ef2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8434523ad4fa9483672946dcc006a037f924df5c1086a39362309e5c3b6ac93d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072d5cb3bbbee83985cadde5ca69aa33f1677e1fc6637c9ceb821cd6eda645e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6e8bf4b7d9254cb70cc51919c6d45c7671dc1760aad8592c28052762842ee2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e69856b6eae3aa5bfd60aadda429c7cfcd610675a6c461166b8675790b5e973`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eba321886c63f0572ac69ff3379891f719a3157c895d61e0498e3e7fe8659ace`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `643532ffe059e13f7dcf7e62cb1b5ee0e7b5189d50cd0aabbf6e2bf81364699c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da2ca06395fed7b52007119afe108f3dabf58a051a8ede7aca7cea23a65b83af`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad02f62a9dbc39cbdf9ff9dcba8854954771403cbf54ef672194c49c623ca7b1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad142c38c05773e5579c4fc1c3ab76de3c6bc91737450f23853eb5086e0ddb69`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff84be02fc504b6929f348c9c317b13938f83550ec40f6390af1e8cc33dad6bf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96c5e9f7ffc94aab9df41517d7020507cdf2824bb27fdc46827c4a5b450dd512`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `289b6e7783d7e22f74fa8029f388ae0826887a46b0acbd4c4d074770d72ba140`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99d39c978b536947948edb2c880f2ac57de68370abdbd4bd39260cd891e4d3f6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8267103f3723a0ec12771b61790c4179b545aed9ea29a6576bad4cea2cb75e1c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9c3a66084397bc5365a645d2976216bff5d349af810f78d1f1c16c876257c5c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `804c15543ea340852b359075c8588ef5fc6bec1b5d0e59c572210ecf52d9f98f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `444d61bac10f9e1cbd249047da6aca3687b09f259878dcaf2bb8edf3106c9786`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c471abcbc9896f8c28bacdf6cf6751a5cb2a11352e0f559457e84dffa59b6ba`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7c1bc59a4c34651e58440007847c9b20816c7e27052dd4c7d88969b028cbfc9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f15df9bbeea73a61e09adb5f198b48641aa740a126974102d721aea8c3c9073`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2baf8875e75f1613554207df0daa5e09a9fbdac800981430cab4d630016bcca`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `914caaf272dd7e48935d7adbefcbc83900c21f67ed8be2f394b3666b4b2583fb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `755ced118ce9c1317e09f167cecaef3c1b8e5e3e23ed274e0d572cfe4d26f53b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d9421ee788c286c8cf083967966154f2ab8a0272f9500726108ccb4a2739a4d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11d3c07e0f3c4f229e6194f28dfacbc00a639a402baf0a8ee6ef17623f43c91d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8187f26203db2e2db0b276719ab70304c45d630e737a154d263559b207f5d93c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b53d57c06ad8a7fcccc68b7f08bfee699c35ac37d3520faf0e8885a4e17f5725`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4015a84ee67ccd629ddf2ca9e1ce625f0f279ef87663871cec16496f87fe0564`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2812583217fd8133c1beeb3de7b486a2646d7becf3d0638b8397b68fab514a36`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f060a6bff34e1ddfdbb988a7ed973349f679b20ed97cd3f9a010e4157a1efcad`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41a4d9eb481dbf014007c6a3ba4d066e907a955f0cbec5fb5c1ef399d2571fda`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e91f5ebdaf4f7622976aaaae2082b680cb9f89b058ff2564af4f03c41d50a98c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `174ac3939de598dc141d3bcba46cd90bd966d3000b1f20a1845df703e5b44d79`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `493240a10824fe2288f355a95290820f3c742db40fec9fd0fdc3df7f443770cb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dc14a4538f78d2417d2b8db2281019fe9f42cd5f0e2623bf0cd4c47a76afec7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `302728b085f168fe9b4c1e9ce6751feac6b02ce905cdebad06f9ca8b46cecb31`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a73a11f1ed794465c52d0181cbb15d892d9052f2b1a90c4ffee68a411b484e92`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `783e71b2ae8286881424309b40ee2ab9b48b59af021e35fa1020ef36ddafe072`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b1f02a8f19447c43d4895b430ac538e3f74016d01437926a9037b38b705a9c86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6a252ddc30dd7bae4751b5495c10a45fe8cf4aafcba8ba20d0ca48928f488f1b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1260c73babbf199c6c4f23aaf5597a44d795fed1338ccf6304144609dba82f80`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3fbcb414163d5cd0bf13fdb20a4aca5eaaede2bc4de8e5bd4d47d29f4bad058c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `04a04aa0bba7215fa0af120ca57146b7d16d7b260282445597b492ee52b59644`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d038e9ce8a66aad1134b36ffc83a02420ecacaf689fa53f2485f7f847050c220`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `de24b209d9d738e39b8e0cc2ee4d9ea3d6aeca72b58788216b89baa08873eb05`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `969eb02b7ad61079fc8bfe5410459e8220b67cb09bb8e349d46881a7fed40989`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6386a142964377228f30dcb54037e14cec76efab86d78f8f3d32acd26b490821`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0648e510165e0a95e01106d41990815aa901fad6d1e1118f51b292b7181374ab`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b3727b08d4949345d1605f4fae9728a4f83715193d4d2553c3e6b7b59fb1c945`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2f96571434e829cd8afd4daf2917f106b61f49f03bde6666c0e689087c237d7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `61c0f470011014da557cfd3006ac9811c7e1ff3f08a57fcd8d7d4b36aefe5786`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `314e1c817fe96cce4034f1486111ca2df5e47ace56aa33d6e5912955075c8a93`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2bbc66408699451e4aa73642f5390bb9d7ffe9a88a7932304473d06da631197`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3a4b34376cfb686e16df2adcc64add66371f76e0cfe2d67c3cfca2632f1a6200`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `096888ae14aa6fec2518ad20a01814b9efde8495683a3081c27c8844854aab1d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `779ffcec893fd7274b2b386b164c3b59cf2c3b00e41fb30fa69aecc00e987099`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e05dfeba1c20adf68b92e3268b83989415587a7de93447b5c524b21f7eeacb9`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `e0affc71d02b8c01a73a9c2a9930969cbb5a6a7fb187dffa70874230d1db9eb5`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `80b7cc0272e2d41f9e91161400415aa91840bc6253a5d28a4d6f4b44f022edec`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `527ca8df0bfbaf889aafdd9ab2c1d717795b7f5c423dc445b28223e14f5fd757`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `f9c8a0da401116ec698c067e5d924076656f9ff4572735ad037fb05558eac7d5`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `f51302f3e451c58d74edd220209c30d07f46f3c223e9770f1e2380aea5a748db`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `f7df76ea5c84780b5f7e8d00befa85cc532a2ebc0e568faf6aa94d2605914fbb`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `5aeeb9de3bffa8740fafa6ba6579abf83644f172f2ba9df27ed94a6c98be577e`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `71948eed3a67dde2b9286fc7c939562cd9f31296106579e62122252b48e3d513`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `428d09610fc5dd1e536b8c4bf29271bcdf4737b490aa8053ff53ab6289e72246`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `23e0703f96b8fb96a12002ee58a5267d11388a3147d9f1118b905718b359797a`.

On 2026-11-26, a Codex reviewer who did not author the model checked that the pinned pointer conversion reads the same native word as uint64. The Lean model represents the binary64 value by its 64 stored bits, and the theorems prove exact preservation of that word and the inverse roundtrip. Native layout and pointer behavior are tested. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/unsafe.go#L32-L35)

The driver uses a native-endian byte oracle independent of the two conversion functions. The direct comparison and roundtrip passed 60,024 cases per mode on Go 1.27.0, darwin/arm64, including with intrinsics disabled. Samples used seeds 17, 2718 and 65537. The independent control found zero failures for either conversion on eight words. Canonicalizing NaNs to 0x7ff8000000000001 failed on two words, including 0xfff8000000000002. [Reviewer program](controls/Float64/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Float64/main.go
```
