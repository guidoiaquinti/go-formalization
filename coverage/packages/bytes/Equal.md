# Independent review of `bytes.Equal`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/Compare.lean) · [Comparison](../../../difftest/bytes/compare/check.go)

Evidence SHA-256: `94f9b16774a64a68408817cc2209ea3942947fcbf5a6cd7d32b90333530a0dab`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4684363ebe4388581904b5679597e5c23ab7b6d965c5c08b29469ce5c7deb94`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2126e0e77ff7bf079d4cdbf8e00522d03ef88ecf200449095dab847134dc6c68`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d93a74a8b0b253a7cc6486009a9b5361c5f93c56226b9bf985983d3450dc53e7`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `934d689a35353adcad62ede04de209000046431e9d1fa5a558a5b99ff133d5fe`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a075ef7ee11079500513bb916e88814b18aab9b734c88b1b63a1c31ccbf1ccc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad3ea8610ab12d158f991146a2328ea3af55b99b47519bfe0059c3abaaaa3cfe`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `04c48773f25fe6fb9d7fb97019f79677c7dae965a17f9165a8d536109593e71e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `10807e7382ce3f8b0bf938e24f2fa4767bc554b9647ff7df62dc31bd5a862622`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9bc3b273ece470d799520016fa9eec382d36ad2c470caa5100185dfbff88fa46`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f65770099595dbe7c7301832bfd9b1583423fc7f38ab4cef070efc2da107d083`.

I checked the current model, theorem, pinned Go comparison and control against the prior review and independently replayed 65,636 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered control passed and reproduced its distinguishing observations. Previous digest `7f4d2feb5ddd4a28d41a482ec044947255bd8f84485c10e42326ee0d4b09efad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fb285752d5a92b4d757f314c486454dc9c407eac0dec447fde2dd5e5244a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3501216850552e832872915c03b49f58be0371589eb7c691340ff461ad12dca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942e023b5f7e024da024f75fb6d4426316e716a4a95b36b5580f77a500d247b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097eff65077c1a62dd483ef73389b89882f6ddb984d684cab1465bef20fadcc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9526812b95476212be34f0f437f0e0042a4ede76dcc358d36b4d853b02af900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657b1c6f334e52f4390480420e7cf8c825cead7c36dcc8206360eec38a79487e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3706f6e8f15c76c420061560b0b171983921080f798a8f613bfa7601280721b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97378ea5d144d164a43188390e7cfd40bff4f20d0f57b6ab649c5bd05af19bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `441166aa2c6a9a50291b4a02d7ed513e0b13c5502538245c78929cb11b62e2fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f73a2ead3c84929aa61fa04ad41e7ec9bc2552f6a8f02ef587314fe25f7752f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93ad8ed76af836c45dadd56a161e6954bd5a3df71b283ae952b98e335c431cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09782dc0d15d205656c7ac8d19847fd58f8eb010aed1b98056cac77cb8bdbae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644dd4c644304d5d76cf9ca8c71b108181ffee4bcf555f812af7241bd60000a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07336951c741575cc63f8102e3eb9e1d7161180b15fff90398c20d75f3b5311f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da49077691ec4761625d5454a03e1163dae6851568b4a8f2050b222d3d90c78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ecb417e5904c6e4b95e794ad74b465ba0f434eaa43177e853cad11006657e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10aa2dc425df0fd28d82a7713f270fa465bc4eb0b7ccfd84f308c07434f32a05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab04c1280488e4c3a36ef7a3bc76fc5c92da0aa72d321387b07fdab049397b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eacd1d40e93bafb76479681f7cd1e672b022e8ce8d99717cb1d4bc30d43bf82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b2061ead06aa6812763bd090b231b6b666f7bcbf53626c30cd8c6c14076a377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b52da8811b1075f27b7d226b7efb3813eee5671060c881218e32814b4be372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c80fdf2397514c5d5ab24c86da6e557ed81d7f4d6a5afd1303c28c85e2e3212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b21a2798a130c62e414e56d4abc834bb58fb4106f9183012d9a63507966fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75480f91d0fae2ef1e44072fd473ebe6dd8234560a70597ababa2a47c971d08d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15882c77e370b641e536044359a984a8b808524c4bca4b1d446746749e972ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5175f83cedb12511c7a8fa46e9d61280616ac9b96e3b6e21c99a5d8823664e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395cbcf21b9fe9e4338c11cb9fff4ed152ad17bc47556329b0d486e7e8d8fed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd3be31943fecf142118f1f383ae2452fc11b69ac59d89e7ef4cd5de5f4348f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533ecb23d64fa1df79efe276e4eca8dd9cbdfd5127a4b21aa1baf1803a0606b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b6052d88f6106c1f7e2dc143f7afa0e3c63a3c0fbd144423946f93602b1fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d69ec0c838960bfb6ccfeb41217be89712bcc38810d5323b4f3300c516fc24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3e3fb7a8c4187f1e9c183a591ff0e8f1e7587b08be19737a55922e9bcf72ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b8bbc82f5943a8b43abdbbf4a527488e8d0409b8210677f97e550b22a65454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d6efb5764296164bf8f7417ad11a319f6e9d8cd531713f55a66439c066cdb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a852c4832c36626b6d9839d3b07427324e25da9d6b2f4df3bd9ea4052488253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaef5df11049f2a50cdb0877bf1ae7389c3fb916d5cd79fbb0f46527c6ba547c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ea4e7514ce8997bcd9b885f0d9ef65f9cef473f13b88ecaaf3e5288561581e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7ecff57bfda0c3498cc79254bc522888312b8451c6fb4809bbcbd99694ba27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab62865764b08ec936de9ea979c0f789aac2539655f9c71b2585e1ccb77950d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3faec58c689e5b177e3243c7da87802ec27779ae46a00b88400433215c2fe45c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47e9087698eb7537f6a8aeccb2d3bf89c03f8a4a88c410c8138100b398cc0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c62de8c9b969d42499603f55393ca172f034aeca749fc5e3b352b206f047d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33d609d0f183d021196de79f1f65c9af25c0745c75c660d6671e70bf609bfde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700979bbc4a40333edfa42a83a1ce9b1d0679887e850fabb7ed519b78680d824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5879786fb69b7e4209d2dd1e3a32dffed0b603707d060671bbda94c0d56b939f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865ca2357c5daec1964391f1131d28638551e2adf2d88fbeb9cb8e43c3e20a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f66100dc74b3db9657ed92a09f516134dccb29b7e1816451f75e1ea36a26b213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f32b642ce61040beff2670b8e7dfb86b11545593aacb8d6f44a9c32827ac8de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c296d8d2d8f22ac82e1c87c7f5afe0f9afa0fe5338240cb7e901cd57fe676237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a0bf17ff710338d2fbf49f153fd5badc495e920ff42068e4509c8fab09ac30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d3eb920b5d8458143475fd7c7acbd462693b314254dc67b4a0f3e224076533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2256b74c978a2b80d057cb419e9a8cc470b7220647e4b463c6ecf8f7e0bd8d67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92e4b68610095a528661bb0d5f74fd70de5e22f3a1b0292fc9c09ad1845098a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0cf3f59241b1c13bbb7debeb4b534bbc7240734a5b93d6cefd6f171707ecf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0f3e5567323a73859451ac92853b77cb960d07cc21d76b6354e3c5af8217b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ab90be72297eb52d8432d2f85b0ca42c49c70ee8e6f6fefcb852670c350243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28a6a0111e59cba91d1ebb0324b62998d3c53023b5a7bd364b00a9cb2f761ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b28563b2b9635bba5edb2dd608dc28a96805b7b1bd413cbe5d7b312ec01b244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b67530e87a89c5ae8ef76f7a221dac35a71f7df0e182de81c24fb09c09a0577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105918f5ff2d8962b694693e4490452a8040aca0f8f053ec0e4c89126415e335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aedb7aae809e531f4075867797553bc9b2185e2e73692ae95817994fcd983e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f286033d7ab361dba2867fedc69589da073bbc4f8059ca0977e834261f49229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7473ed92458d641f98edbade77f572c23cd1c01eb663576d79a9d078814a45eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `472190c82bf72eef9668daaecb7d1168ab62cbe4ec6979d954c6773f04e08796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd801653e718086586652ddafeb4288af419bc47299dddf89547618700d2651b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6995abc2279e0db494af7daead5deabf1095b3b366160cffe0a69d9c7502cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3366652d75913446d42c589198144b97053eefe8d9272ca0f9ff3952d1ec0b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7c6bf7798b05a0294dee37fd67f88f77c72bc4632a8ef4e609e897ea396026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a562b7780b29dba78a4ad8cc2eae6dd33a47c7db715d8c09a995ac460cf2a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e0be7d60da7856594a64d99d5a663ff021d4f5b053b8a52e9b392fcaad1b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30f808e59712f7fbf685081dc63c97b7533c3da65a3bb2c16de7ac35342a9459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff1041429b2f351dd74696719b5bfd6f8d22d6efc698cf1bc9e7a0c536fa0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec3240b231675c1addd8f9d3d095372dd0226b926f5929580e6e17c01113c70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6420a5fb25a87bbd18f900fbfa3f48712195e9212812963269d038380772785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f773e19b1e0a9bbcfba5df911e43a9559e45cfdb7ac29f81eb9c8eb8cb3d08c3`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41db9f81bd3bfea6ac0373a517f4897e26d962ba8aa4910a621a30c4f36a90df`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cee7b27a4ba3f6a78d9602f2ed0c20bb2046d42e5d0ef41e549a3c621dad8141`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70c399f81af73fba0e5763b9c1d8c8195a18a139563b850c4cb9307472066c03`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `095e451a6f6929364290b2c71fdec8d741b7164a88c54b775f328019590c3f3d`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e14b960c3d35522d9deebddb90e5ef1c48b2914a85c8a13a65ad628f7bb68e20`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4b7204150b5e98078cff07466450d8b35ed079d90286fff852bcafc60761d17`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24bf1e0528125d63ea16fb5805eecb374b3d281a7d66bb7f1d518a0d65461dad`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63fd515907633cc81bef631768ab0f918b800daed23840d8a6c7a486be9da52b`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7737619a6edad5ca3ede2572a9327181b11e02ddec93a4b8d360bddd2b9564b3`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `095e6b868aa347758cd404746bbf568e14f2f1530cee782603c42058717d5837`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73e773656e3d67bf000799b2f67d38d1e7eb49683d753b8c2786239e67396367`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8cb0c8bf968c7ead0edfc70c06b3de305eb7d0ac06881662695fda93ed4ee9f`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ec4b22addd7aee5f2c70f32415bbade97e8b17d6e16f340eb67dfe4cfedca6e`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0aff31244cb551e9f36ad9a78fb47d966a6dc66b842501f1999f5fbd1ee18e6`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `460942e66c7af150ae67241e7d665683aea6953063c7dfec1ec13af3414653b7`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `598888cbece04095fa2c861d78d77fd47c8d8e0096c56210d0abb52a24f7a8c3`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38184a971e8119645c0a55366d27f55d4560b2b8642ea013145ea8a32225ceaa`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6478179f087f911e940fa78abc3c1030f67df3d4334f63bf3bb9e2a8e53e5470`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `625cca3b16d550d01872fcdf8388e4d9f3bdd98ea6c273dd7ebbb68b2ab828ef`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96203342c9392d1891f0056667db6a63e95b68cc1dedb7cf6083eb59b1088019`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `032a471371b1ebd22980fe25f1efd0ee2f960c62e1f5e0c061ca3999b379df5f`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50cefa611527ca77d19e5ac474b215980dfa45dc7b9e63afcc4256ce9fc938a5`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3af468ebc347388da9f8e4cb47122291a68b0928d298e621dcecf4053e7c5229`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f46a49ed8a32bf69afa84f49b1e2648fd3c1d6d293a0b4f65c428becdf5faf6`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f72192acff705b1ccc5adae69aa1ee8e743b90352cdd3d7778335b6b3d8419f`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d3b0511d85fb4720545f8b4d74e5acea42a87cfadc2412e6657c2e692dad0db`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcb58de58ee99d069706568d07c042ace77dcbfcd6dcfbf08e7818b5cbe1b4a2`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b92c72549ae9642f78183ec88efbf2d5f7ee07a2725d9b98f4a2e92a438362f`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a137ae041fa6a168b12dd582b9d1e67064309783040b849962788995451797a3`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18366859b52ca92eab0214db7d673cb8985ac8c4c7c2e870d725aecbd6cd95d6`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `159f13bb6d17bb63820dadd43095aa2ce5b39429d783c0afd1e762febc394733`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b33a20b477c3f7f503ef66d7ada908ffd55d8e1115f45cac1d78caa5ef5e9e89`.

I independently checked pinned source correspondence and replayed the normalized `bytes` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `588ddc5667032d78c694793736f4e2fc472f277ff16c3885742d6957a7f10fcf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca719a0e5c9d8524b62150fbcf6ce2752d3506345b8e8a8f0ed213bb3ec897c8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `36340f8f4c50f0774b1d5142a8c671e1f10406f45190ebc19426528b003023c9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1f8c5e3840ecca1c862810c220efc0e97d7ca9b08b1020573123f812e322b878`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b23f151e840522ef4295b2d10a8b9171278d1ac94cced13558a1e7bb5522d134`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f1c266bcf025d736df41d9040658623bf00ba6d86c19de8038ca1e3d19dff9a3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0adc3009a67c6d053237b0cb480031aa41b8515797dd36e43fc05969cc095010`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8eec19a7721e2030434b050156f030981f690441b98babeb1287c0e76743e916`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `41247a94d8c168cea3e623798588a1a48a0e82a5c92b240e6cac1bcd8638042c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1818b89cd4d9d790707205910f2322a603d05a88c21b7d4406f0c52aea3f712f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ec7cfef71a388c43b84fe93dd8eb1fa128d6f64fec8decf7c9fa5cf37bd00fa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a74a0d1fa2e015897f5f693c2f829d6b63f9a7c293b27d9453baa415811ba4cf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e929fd3f0ae116b6be0ff03087bf6fa2750958e1f976119de733e0a4cab2fcea`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9f2697eb1ec8d8d042f0b53bdbc038271c356b9b7d5e6dd60cb732a4df74f945`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `bytes` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b17230746b94364570f7d0025ed1e98820da071b5debb89ea24cc937897f0ff`.

Go compares the strings formed from both byte slices. The conversion exposes the visible bytes of each slice, with both nil and empty slices producing an empty string. The Lean theorem proves equality exactly when those byte lists agree. It ignores slice storage and capacity as stated in the record. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/bytes/bytes.go#L17-L23)

The registered comparison passed 65,636 boundary inputs, including every single-byte pair, and 60,000 sampled inputs using seeds 17, 2718, and 65537. Go 1.27.0 and Lean agreed in both the default and intrinsics-disabled modes on darwin/arm64. Run `go run difftest/bytes/compare/check.go` after building the Lean executable. The intrinsics-disabled run adds `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=bytes=-d=ssa/intrinsics/off` after `go run`.

The control passed nine comparison fixtures. Treating nilness as an extra key failed two fixtures, and comparing only lengths failed two equal-length fixtures with distinct bytes. Run `go run coverage/packages/bytes/controls/OrderAndSearch/main.go`. [Reviewer control](controls/OrderAndSearch/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
