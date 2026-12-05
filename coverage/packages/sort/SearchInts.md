# Independent review of `sort.SearchInts`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `ec34f947668cf75ad4dc1036146579897aeea8769aeeb536863d306cb3810657`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SearchInts.lean) · [Comparison](../../../difftest/sort/search-ints/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `85ed63527f18905cbf252cd9fc00ad84bbce7ec9347198e80a51aa9718db74c8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `18ed54c636efdd4ec45de48468c38b2120cedf0068d1f3a4c379fff5195a137d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5ed14f9bd4ebb32d5924cbb3954e486e8fbe04bd1922a8d296924ee2f1ef8c4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b224efc4d727ccada412f3f3f3ab4361e28aa4da2e6eec86f981b75ebca34736`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `399545de022983c301503e8ed503eabe28d560d855f510d713e2a80d64bb2965`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `249784dbb9eda7fac2dd51e380864c7bba5fb6157ab873f351cfcdfeae70dece`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ddd59c5911c3e53fd7cbf36ed824dd6c359cdbc6cbe8f3f8e08eb2d609c6996f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b6f824a60042ac5c916ea550a40d585bd4ad792dcd239be1822dc7f40bf97c91`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `dc9eb38ebdd8f8f208face62457fc9ad9a0f7a78497a3ea48ea3ae33ec7795c2`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ff7e0cc66f2cf52e8697833324df08e9a5ab12f25189fe9f77dcddf991f39094`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a578c5ed46868cb817405e406be822962e60b3a64e73e1370e8b7844afaaedad`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7428e7336708ff09cc07360b70bd5dcb41881fa6553bf427481ffbab4edd1045`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5c89181c31d279b46cbb5ae1537aacf304c3bc8a5b043a61cd00636320230bac`.

The source uses inclusive signed comparison and finds the first eligible index. The control rejects strict comparison on equal keys.

Pinned Go 1.27.0 and Lean matched the independent oracle on 8 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed six cases for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364eac26997534f0c44b78c22ce9c1b6266d85b376498e76b5a7a99962665616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25921fe1b9e01a534ae51c334313d13fac0aa539a27d56cd320085cce949dedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f741bdaeaf522c3270701f2890a7c452a0efbf4df3056389f50df58951c0c97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cb41d01280a0828343bbd61899204ad7dd866c31466e4ba254d45e17b6010a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72312b6b102c4be7c1f201fa78c19be87aa89bae81e73975fde8f87886f527ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a97f514526d338ab419275bc1005e71cf86a279689fd5656716a06a5579dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0b5933909a3024051ebe3bec8e8a0eb92aab6f3dbc3d5127f39d6eacd176b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27c9b5d2510329f2e89cb1923eb7251c8a09b999c0061e1bce3cb5a14a0e5a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9fcb0ee48143c2a54febe5b4ab6d042a1b09df6c32fd74686cac1b0ec5250d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74803dbb0b5c68e06b3318b8bcc2e2d1783e2ba7935cb76c8191e68bfdbe827e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12040f45b8da3767fa27c35803b421592000996cf16dea3fe2a261b542e7038b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1096db4ef88d352f5d491106660b9befa55961acc4a198e3c9fb2cceeff7a5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6239020f1be7653f6887b3bc6e2343c1965bfecdad3e56fefdeafdf34f6c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93319400a738d6ac704cd4b70ad0caf40138b3311deba044c22a0de51b71b317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc65abdfdefe45a134a52241b463555d33f13ff2aa916b3915e2debac9833804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de52eb32239cea6fabc1a9a3e45df2397eb278bbb68766cae93e4501b9b4c201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a129ebcbc5df24c88c31b817e461949475baa6a408cff3c9bbec5440b2d9ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e29c72e33aec97c029b934ce01646f2662c45d1d1aad83cf7972811cf71f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb00a6089d79f3859cce0b433fc51bfe2011da88480eec772ea0dc5e5a47d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ebc6e9e887261877a367e2a156e247d612059f4a1035801f1a6ff3b6312a4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa00c3c9ee9509e6342fb9df5f557ace062bf8e60c55f33d7d44b8317f9a3590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56b27381ddfd28d4b08a1f6cafd9d4510e1cb315259074a29d27cc3279c478b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53725bd73b83f70cab5e85d275c7cb4785c133143c5f30b179ec1eeb70b47d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095416ef1d6e070b148a660120f80a0104d53a4cd9cfa70ad9ac5509c9f9ae97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e756ea5cdeeeabfb7b228f1a4b7ed5f78914bd713707d4df1e5308ea50890aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea566787596c96872e59a3a2d98793d935c791008a0cdd007fe4707f60098d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `229824c4b210aa89ff7e31477782b0b1168708c9499058e9a245dc477a9bffa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee28672e66248d0d4540ba53585da18ea1025ee2bbe21bfdb7b62fba7f6fe54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c0902cd36cec07c47296084b5ab5180cce4c2ced95b30f1c2ac1a3d853ce6cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b2988112939afa8d45be8b6c389e56e432424070732f373baa4787179a7c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a305b60c2750cee80314fbf5e8ca760b912280265a002052700077a743086bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61b637f224fc98c78610cc071cc79e6645e1d6475e228733fda8a349dcc012a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3330587c7efe3694770fc283e65da907ad53c1a1bed9663f454aac3eec7f77d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5786e97899ed1bf4ea8eb5ddbdaf550bb3cb753a6816cd9dc6e65ad66840fd6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d3df183d35c04d4ceeb497d965057e93f4cdea692789101fa5418dad3db280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbde793be4db522712e0e36371e4d5a15e4d811de584bd19f24ef7b991d96476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0262eb574d7f85c4760569d75e382408cc9de0b9f462dbaf490aedacef117319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e15cd728c229602503c584d2f8d2cdf80f236ce417d8391864cf821650b3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7314475e0ed710a0d379637b48f0ea72d2851fc338086b5fcfc279cc46415688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7840fc31b8eb9060f3c07960df84ef2f26016ff6786342f96cc3aed13c366ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10c13395c81a39f3cff03d21843bb5dc72227112ccba4fcb7d19ac9ec3aa585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2f35470b0cd17ff1af7ab645e9a17a65ae715adec8eaa953318377064b7f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd4a1d8dbf6c01666b9d5490453d52d024a14de15b941617730cfcf4fdb07c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a0929f73bdf612b7624ca37a44e4772428f50025ce5eb7bb2f202ad3d9c68b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a294e73b3132c24df469686ab9aea66595c38d65bf8921ee5d984038cd3cfa7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e9225be271da4406e57a27632d8725d757a3da5430a9696d6ac673d88ba812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e441f6b10fb92434df8e6590270b4562892f1ea4b6db47b37e0c46e414c631c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa6298a4fbeea155914e8145f58253ed996887db2efca65b7a53484e905d876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d2f081d37deeae5f919bdd137e24654bbbc9cd33ea1d41d44e6e6cfb978ca5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a80e5898e9b79a243fe6e8b3d9ea6380d9e0cb6018bf188c41e5a671a3651b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef62219b70672435a385b6eff23bd2e595b16dcf542749477f905ee82de9c249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `042891d5e2ce3e8394d0a8a7a6624540ab7ec9c11d5425def844f2f2e9f6d4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a349a4b7a25fa69d07efa8f89eb22185548801a819ff6ce8ec91d2f42a7d6405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d50a3d63a2e081222d36736ce1f28c4066043bcd6b9628795a37d0b9f46dbd16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26f3d4df0473b7476bd10b7bc94bbecdc506bbdcfa197144a0e46ed959d4e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642e9751e3c0e6cb29e670891fae03bdf38adb4af2ba1a4eccc128851ea92054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861f91ae24a826beb1f118346b1a8f754d2041e084fe2a0c2425bfd003142bba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26e9d3af1104a40f165ee731820e99326c93d5dfa2c00ea25012499cd711fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3339db23fedb7ec2d4dd65ac233d5480f51f28372b7c13fa372e5b2ca5c082a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b177da973638ba30370dbc8c3c00110ba5ba316dc90bee154d90c0adc7e81cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfeaf175eaa1176169fe26c059c0787a60f1e157e9a973c23d876ac73fbdc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd15ccdbbc7967bc0f13ffe736b17fca0acaa4ea9aa5432f29f052fee491c9ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0663ca5c4f84b85de68f48d7771d21baa17c9abc3538f1f4a0f7829479e08e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1091718be44a01a6b6c2f7a2cdacb6110739fb0d5e0d83a30fa25cc3652a0a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3e8914ac4580c2b067410f358365e720748f05f8dc7d59b745ac1ff67a1ce40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a1a6862d4bd111d79b44309a561ee91a669423f257755c01ef5c90a68120c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e2f5f508ff0db56f127b2571b853cfb7c356a257168fd977c9fc448851eaf96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6ee783e8381983f59e630c13ecf8d604de602d3a84b0d2a55da4c773de11414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b95e09a398b86631ca8e49da7b16607f2d54b59d0d7f20031071b3940b11e20f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b744dc7563f7ace8a1d41f0279c11f6d897533c836c99806f350fd3bc83e2fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb04b276e32b333588391bec6faa76b3d3a4a66da2ff4b1c4802121febd5b073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67b416fe906ade870120c403246206c8a5d9efaba2946df84e475476f9d6c854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ddc305b5565fd0fd449f99f76e389b8aec203458b20fa7b2dbabd1154e25af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cace2e34369d878bda479e2715c5e4840ccf1de55252844a837e6ebd985b09e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad87c867acf917f1a53820af345e852f776556b7802774824cf7705e5b2a3835`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2539e65e1741b18c43bd6277fb1ddd8ee6159f67b036aba8ea16485ff8602594`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4c5ca8cb7a2cc1b5ddfc017abbbfe10a6f7f10006d0204ab561b59fca588902`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6de8e3dfc26ec1a271682b8b25cfdcb1c16d6d200e0d7c1c4809ff1b2e90a3a6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcf8b55d749a8c9c220f671cf202171a26a23ad851d188c72766cadd3d65775a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c905848a9177d8e7b6811a2ad2057fe756436b4680a1ca7f698c102fe39e75bb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c85b6ab0e8e612b6c8f6c58fe71b094185740f6da506a5ad6f9497f3742e75b7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33eb370d19bd21279e3df99cc0d45ef6b7919f26adcf2e44c144e32015e4dd9c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0db6c538096ebc6d9df72cd95196481603efbe9f0bd965a38f861da2dcb46024`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8889c90a2585d9bdd41d81a3b4ebe759ccbd7e347f71f169ff755c7f0b48627b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03564fe077dfce34cd4fc465cbe1d2d6703114ba739711fd12fd62063889c8aa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98db06dd4bd8967b562ebd3830f33c59ce9ba98afdca35ac92ce2dd2cd62a53e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57afd8ad6aa7bdcb6ce31eaea3d32ea1043fc525fc3eff3aea85777face83c91`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fade53b6425a14fa44c276c84374cda9f77746a72e4b31ad9ca1f44ad784e7e7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `450fb2c3f718b7bfd5d138fae4a8dd0d030c192ac5709e775d8c12a9c5b6858c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6228467242fdef6cab69472527eeec10ebfbd6942452d03c8fea3ebf7a5c93c3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b45841ba38aaa49a550cc450bbc2f83431e9b0d53235160fae701dc361e1795`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f2300771e73b38452c7d0ce50687a448f0e8f4e7b4943800567110f05a77f45`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `952e27ee8e692dbaade1ce0df8ab1fb69611188b968c39026785554ad9ba1b7d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e65ca394623d2d0f7f33c8c49e652c9db7901eed15c31aca115656e9d1c59aa1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b4909bd519742aa3911886c46a8184b3c6ec0d1d3000bce8416f438b2a0c5c6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a89d51e03cac19dce97c6b5a372d8e251de20f7f28db5547d2ee041f2c8d1c8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f84f45ae697227eb50da1b895ccacc3893fe902cca3ad687275ea4cdb9cc8be7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adefb25466296e74244510a085017704bbf3657e8538469df67d7f7238c2755f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcc427066dc06b2f980c327598b07f2d9c231947bad8f0a7390ce3cedea31863`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba69de07fe77e91afb3731a4faf2e6be7a02529262f8ca8ed1acc0d89a0a984f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a726ab6c805c625f760500c62bfb2a36d966df84383cf85d223dd13e5d9a1cf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d997b29f56eeed0dee807fe14e0072caa7928536627e8b107cfa99e4e042f92`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86e4b6eaa797c78c3eaf6433a26eca097afce6789708b6b2f4d3cf0ae5785415`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0b5213d7f1e5b6bf9f39b89ba1922d70f20032dae9bf24d966bcacf58d37720`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f528a0a25af39a50e8936f3e62ba5edee03fc4d0d3f89e62521cc7952054e24`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee5df244e9b01fb3b85866abbaf8bfd2687bc26a9ca7d8c09ba457eda8d2d63c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82c54304f0681fc05cee9b1cf2204f5458064e89903b23056a73b4cbd347ae76`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36daabae389de6aca7c2b8886931d6e8bbc1a544152618dc4e6fb6c11a0eaed9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a685e743c291122dc5448d645abe0ccf5f74d943ad20a956f5daa708bc15087c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7c49f0717cbc9fddcc80a1b7434d287e75a3b2d64a6148de4533db11569b3b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d0072c61a6d675712b1f712b4d4b5c52ca77269d224c09491ae5ed43147f55d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `437e01afddf7f565561b2226d61e021c3ed962328abc7390549e42cd1bccbf6a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c778edb4a7ce5bdad637b3fe20a68acf27c889cbd362b57f22b1d6cc647f7675`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3af0d62dbfd4a7b4f571b6055c9f0c446b90504024826f31bff395be030f4c70`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `234c4176fc70e540381b144f83655c2651e9189958e260a4488c5a307e485639`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7b262ac9e9105ecadcc6c69ed76e311cd47189181a1e344348fa4a43b1384b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b5887cd8ea845a2b2b720a656fc9a47a1ac6448260ad55d405756875205ecf6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2848885844dc03a0331b997a7061f98c3e2075eae2d2360b9e95be9f912db13`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6a9f5ccbb3f094f9ae039b62f085725d4621a03a38d579b8a86f3c6a185ad1c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `add8afa9487cf3fe1252b4c4460299796e5d7a2a6da3f90bd32166c368d375b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e0faf71e4b9e9a1c8a3395d432d44a0ab9b5a0ae25f4a8766baa3ecc9b38eb9`.

The wrapper searches for the first element at least as large as the key. The Lean model instantiates the binary-search interval with the signed comparison and proves it returns the partition boundary. Ascending order ensures that all indices before that boundary fail the predicate and all following indices satisfy it. The Go unsigned midpoint recovers the exact nonnegative sum of two valid native int indices before halving, since that sum fits in uint. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L58-L73) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L119-L125) · [Lean model](../../../lean/GoLean/Sort/SearchInts.lean)

The Go driver compares against a linear scan. Go 1.27.0 and Lean agreed on eight boundaries and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. The samples include duplicate-rich slices, native-width values and keys drawn from the slice. Go passed all six independent fixtures. Replacing the inclusive predicate with strict greater-than failed three cases, including the duplicate-key lower bound. [Differential comparison](../../../difftest/sort/search-ints/check.go) · [Reviewer control](controls/Search/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Search/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 8 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/SearchInts.lean) · [Comparison](../../../difftest/sort/search-ints/check.go) · [Control](../../../coverage/packages/sort/controls/Search/main.go)

Previous evidence SHA-256 `230b986449bac0b1503d31923f1aefb59fee0af2205c1e0ffef789b54092aade`.

Previous evidence digest `8d3cdd36f7c02b0ff640d02fd73e304729d3a75c4d37892216f74fb72e595595`.
