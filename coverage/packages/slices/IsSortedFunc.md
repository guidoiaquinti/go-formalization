# Independent review of `slices.IsSortedFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/IsSortedFunc.lean) · [Comparison](../../../difftest/slices/is-sorted-func/check.go)

Evidence SHA-256: `35267b5c7de1e0438e2acf0e127ae6fd52b1d7608f77413463460d9c51b1f5df`

## Independent review, 2026-11-28

The source descends through adjacent pairs and stops on a negative result or a panic. The control uses a traced comparator to distinguish the traversal from a forward scan. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `1d91d2ba01cdf32a1c288ed0352b18dc4ee18e191db24cf0f850744393d0f011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9444f1d9f9e6ba9ae3174c6c50fe3a68375d47fedcb4805a91548efe2d60ac41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `670068df150a4d9473be7b5fb66466a41acd9ffa9e376f6ad85dd1d41bea2308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cc250a642bccad65c0fe8470d2b566635afd3bddde2eaefca12ba5d0266d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1889420419d8fcdaf329a8bfd2de33df315495340cb9bc5f70ce54953ce0952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e785b66d47ede959dadd32ff273494cecbb1fa41bdece026bd861ab7b31102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9539b7c4dfce5f633abbbc2c765b194c73083e6385c04d629714341edc7dda8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c79db1ee84daa51fb3030943a265bb901f5e45a8e9a80568d59dd86c9fd6f61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `936519d50ce80aecc6fd37db3db1f2f966d34984a578b28c81bb7dfed563df56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec3fe615e899a928b4a365f41dbafeaae514fb16a310a05accc96924838feb9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f3996ec0ec9a23241e950acdccaebf46e73072acaaee5e0f67948f1622c3e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cf207e8e9c512408ce79742c2e3cdd6fc89882c81f115b0ebde2fa34c64abb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da22248dc82c04f88ad7847b837703ab192638fe9b4c5822742f589a46ba13d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f9e3e0b75f7c496eb1770c41814594c8bb3a29f0c707572d88a80dd6d29592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a616ccaf0cdff8b14be263afa7c783b41afc0420bc158bb7a6c20eaa3bc4422d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21e16193c088141ea74bdb6efbef5c225b39362afbaf8fa07a5bea053aba9da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd9ba349f1968d6db944fe4126f8592da0d5ef29a2b41ec55eb7b99cdfd7df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95cf9dd5052c87f053bf4e168b1ed32a45ef87f6b2139943fff6ec14e8d31150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533393a8fef085f6ee6dd7f3228673197134923e03b05770f482d6aba811de00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f369de54ff2d9e190b2cfce9e6c2988285ef5c014b98b9b071c7ad55195c5f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319493acb557212881466e4a1ff6242eebe418a4d458077e9a43b6d35701e899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afefc60843d72e3b7505f61dfda0abc3152c6e3ff79e2bfce5b35a60f8bca778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b328ba8529433dcea540ac74029aa6ea6d49823fe9fd02ff6a6d86dd544f366c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692472a7ed5d238f3fe8a0ff2ff38717415245317bcee5a4066b3c5b9c86ef21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb18d1dd24353e231727ceb847aba103a30ee7a7156e73b5568cb5d6af65dbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47670432c6e3af8e08a84983a273342c7f5b1476d0247f383678637647cc397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3662a6a17ae915496986fc1f2a0a75a17f0aed3e1ced2b2064acd984a8364d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0014dbfff8fdba06ef609870d1be09d8e2e56eee6ac43c75a3ad877baacc87e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278149103dc9d73473ca91f95411d29a95f52f205eca935b50bfa0ad1e37b0ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761411bad6ee28b1de5ab155bbf79ae70cac35991fba0edef51a4a6893782003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `197a2c8817110da6621df390d16e42adfe2253a5d75b3c31c320127548acc565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8585470b7f0780520ca3d861d269698f54e343b7a8d63de7f96e82aae724531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a02240dcb1141772b5e04cc66688f5c564ae09dbb3e6bf60d1148e239e09b445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02aeebda1e70859111c1c4705296055571784cb38bafacc0275e55f99d19dec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2750ea0be6cb3278916498653c5f0ddcb605428a1ba344e5940a65672cec993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b36b6b36f2cecc525bcf7f500e7b1ac0b36ca19bcf11553d5dbc023ab22360f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ed13db87d6b80bfbe544bd14065a82ded9ed2f58ce5d8bd2358b76c43174124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565a62f004e7e9ef806a9ee38acb228cd7c50011b315f2445a66a98b793305eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27bac04eb8002be19e3bb55a84e5dd2f591824829145725727152caf8eecb299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719d0b9a738fe2893cc9db732715ed88bd9b3c88a03c39697d70124f1192d252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b9178fb0d39400e387556760e3f631c9ed5c680bb6c65a55256b22f6f657135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44743a21e4ebcd4e5e7e761714e04f6e4ebc340dc149cbd647b110ce91330872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8124581a0aadc0ef014a1833f626e3d2f214f258fa643fd0de7dd70b0b8d1d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae1aa52f49518a93ea475f6bba07ae449e43826114dc924cc1f00f70c119329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62e3f9d1bc3a298528f688bcaa345f44c79e4852bf545ac78ee66382e1c7026a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca119e96dd0582125618c7f769587d8ffa81bd44f6acd1e03ebd24846e14e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66664274c7fe670499cd533b89e006e02d74e22e5ea223eabf7b2e1672a022d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a09502530a2804611c6e60578c3ed571d32365c8354b19f0886af0dfe3ab858b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df2435224e52f0b730dfa15c61ec1d77abb63c121adb5f73a177841abf696be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0c7918d70e7d43bca96835c6bc2be13dc57e821e800d9806ad9e74437937e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fecc9e57edbef134c9bd8d3ed931335d0dddc2f065fd807c830d2001bc3c283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348cad0d5df1bcbdfb68f0a1559cdb9b125394b129154a0be092de2f8b7ad7d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008829c2dc5fdfe1cd5665603c05ff30e9c37ecc901a362d76a50356e3a8c435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404bd62581e905a06c27f1249caf5bbb3d61e5062f13a18828dd2676e120b022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3897842e15cd61fa740bccaa6ff98413f5bf8bc802bc389a8e44b42a0d0c067d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6995cef564bc652ba780c4ca88a6be584f62666b20905b2a068709529dece052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681ccb984d8ab557b5b39ee32ec85e65ca411e66ae44e0f8b808ce861dc94789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd54d87d5d0135074ec7d1300ef2f3a69108bc41f07a4e56f43be3aae253f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1d477ed7cc989b05c589cb5dafb50603c94d96afd5c7b904f9519681d7bd4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b911bde40cba8cc3aabda97fad6e4ce59459eb7748c7bc5f7ac87bec30890ecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f742b8897f1b380f171741324df13fc590cf7b8d6e5b7b8d9a3f67b65dd80538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa02559d69ba4f28ba8b81fdc83e1d0c5ce445d6bce73b138818efe89baeda3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1373b863eeb6f39e2428e92db064439e33c8e8bd01561b686e075e7f06147855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66280894cfb1185a22ffb62f9121ff50fedce05a05e2375ac149125ff20a3cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e89c10ae38df3a9dee40df8cc58daa29bc1a47d1a03713cdba6852f661d861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ede2bbb37abe148ad610902ff6c5dceea4c327f48511e4565e937fbd639111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fbbb25dca7925b6aa1a31cc668f4c0c3b4eb70c3a66d76e4b817dbd90d57ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa028168342f459bc605b4f63e63365350fb23ae1db6cc07a71519c359e8dd44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1115174452cba0d784a9d26c2577fafe14681f30b151e9dfe7ada110a7ef4e9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856389152c776ba2ba87e8d593df9f853904177e842e3b6039583ed3d07aaf08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7573d26f63bc4502e3a138165bc339a8a12f00ddf8f796eb931b0e41767349ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6900261d3184476750e7357f7373cb25021bded176cfc714c6342063022080e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393b2d5020fa9eb4c291124f73ca31d60633d73977da059edf94b653bce62033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d43148618c164acb9a7fc8ac6a4fca422872e23b11bdf2a7026e09087b263a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7603ef3e8b855d78eb5f94e6f96f475f3579d79be53f71a93ee2395e9c5183c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6da81ecf0e0d867371716f979dc9103a7b57c5e595c9351303d38c4dc52991`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a86fa7c076c8ea70e0813e256e81a4e08f6566128975e0c18ce690bf621104b9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cd158a59bc3ac5aa73c0d249c4bb7606b5165c42f07f364fd28143317223b64`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `483314db5b4b5ab1077eaaa4948cf534875039308ca027cf18efc02a5f466998`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf3af9de077ef232d111edb9183d3f0eb20d6457bf8a2eae4a6cb9d2878eaf34`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `800d94134f2bad019a673d705aaac6972127ca4cbcfaa1436a7fdd57c8ba3a8b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c2bf5884bc93aaf1fabec21f2ed6550129c78477b935c7cf9a638500a94a101`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c9b5245c1be0074eef3eaf25de20a1999e3804c2bdb0d85f2ab61def5827c59`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `323bdcf526f6e5aaeeaf1a29caea01d490db9e15837180e9b495ddcf3bebf8b6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1afd25e4ef98ced2671fb4741498d88fed860ef6870102da40042f1fb3899a6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ee93ce73ee79d736a25eedcc710259653a91be89b8ade1094d5a5058ab5576`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2679139ffe8025d8e3562dfebcd834417b6e0003603661c8456e5225f39af27`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21a711827171ee0f425a222d2126470a6736320e3c3df19d4e7a21a98d066836`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2ad76b04caa55cfd6f395acc0e8e91a0e4d22905a5993ec2c01b797031cd123`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eca9c7f7eca86591075ecc9994e26baca43f0da3a2a613d20fcf1200da746306`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea9aac32f58c3c01d55803e0e2197d5d0036849c530a8109e6482453950a3411`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01f824afe113c9a6373b1d340afdd322b35f29cce1989b4a3cc8d0f7efc0d5cb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f0325b2697c1c6c0387840288d798e0c39d7bc2bfe0606c0b2cc003b6167044`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b143785cecc68507ad0d02e89c1657ad91745c123cadbb91109191957f2ea794`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c05397b7424c7ff63ed99edfca3ba9a99bf2fc77ce756fe71487e3a013332fe0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2da05667122ba9a5b67cf3b3556181ccc7eafde089fcf0e5bb3da14ab1e69f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dec474b9ddbe6942b2b741e49333176e5fdf0e9d45e394d7103a65b95e72485`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49d6dcea7fb396391e0cab3cfb07d91573d527583669757e0fabd4368d4c62a1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dece63a4d80d9ab076770aa33890c9624f88ffc773ca19f3f1e42a99b3dd5a2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f698355b9cf14f261d7923c823581ab9d0dff307f728cae01f97afedb9bac95a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d774c1b97a17d55ac3d9637fe7e1df83a40cf36fdbc08a5d8ac229a08cc5a4ff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca485b5aac101bc7daf54457b44f528a938907aec84ad7b0ad2752084965d599`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68f3f97ec0551a93d8e136d5bcd47bfa57e5b57ef11b70db3e390e3a3992b53a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc57ae691792178c238b24c52d93f6d4b90146db16c50777b439cd2f427651db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `355c098c6404030f7a77b8a29d8e72f2e3a9ae82f14bb72a6a36d43c7be04d41`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70f6139ae9f14f09517285b5d6927497b6cdecb04a1f2620a05affee6b88abdf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cf1913c441c31b2bab27ceb5907bf9d13d25ada5e4b321affa0311ab17c94d5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `274c8b12fb6961f72d7362ac4b367ac22545ce59d30acf5d60c9762104a1d0be`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed57d41ecd596d9f5cfdb545e74e1c2350ff2f1b087b8bb8ee6cf63423cffe6f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fb9dd971676656e26630a541adaf66d7f8bd701dfb2bdb763598a1b9181d45f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c90848e2066203cf05f3f411e5fb79070525ebaebea5f675bd05cdd2e750a43f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5c789e6e6a20ec529a2a4c1561dc3aa3aa6e66e629ca31f6460434a935fcded`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78047b218cb8a93fd8cf50484951a5172e0b5e7ceb12b8081c8d2a2a4565c679`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d3940c0a985022e6cc89d01ed5e7ec1db942b66e1a8c82d449eea5b93a3119c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b653fec5e7db66c392c0fcfa6d0f497d1813a4dac76901ce1897c812957f060f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e83cbbb1f74b450984a5e168299dcaf80033272ab0ec3a96a45f0c3df33558bf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc0a0199bdc17f467e68184be070b95d9c2da0151799d31ff1e67fd2444d4085`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae2cb6b380cdad80e2caa05c9909171d2291bac0dbf0084444e4f5210ea09796`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `137e9cd54b4e1167cc2b422d7487c665db5dd598b8ef5b7cb43bba4bb5cb500a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a12cfae1d565c952539844ecf33d0452e150acc836d3a45054fcc43279f54f66`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47f4f6470fa283c623ffd12edf0260a7913d20455b0b40b65c5f26efbf78c9ef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4ae900cb5a1b0361eeb4e840fdd74a9f0887b9a9f71bee6f71d43dd4551e6c4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f76a1d331f54dfe5c58424f30f95fd5828f1f940fd3b88f94d2b16475a49bd68`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b62b53249c05e0f12986a1cf588ffc13b3a4adbd3f26d154f0929dbc8b5058f3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7e38c13181e5c7e857e58a05fc5a8566295387dfd41b946057e95dde81f0d42`.

I checked Go 1.27.0's reverse scan and negative-result test in `src/slices/sort.go`. The Lean model passes the right element first, tracks the descending adjacent visits, and maps negative results to inversions while propagating the panic category. The theorem equates a successful true result to every adjacent comparator returning a nonnegative result. The Go driver checks argument order, trace and panic payload identity. The scope uses fixed elements and excludes nil comparators.

I ran `go run difftest/slices/is-sorted-func/check.go` on Go 1.27.0, darwin/arm64. The comparison passed six boundaries and 20,000 scripts per seed 17, 2718, and 65537. I ran `go run coverage/packages/slices/controls/OrderSearch/main.go`. On [0, 1, 2, 3], the native trace visits right operands 3 and 2 and stops at the negative result, while a forward-scanning mutant reaches the earlier panic at right operand 1.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
