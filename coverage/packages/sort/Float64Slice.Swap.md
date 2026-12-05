# Independent review of `sort.Float64Slice.Swap`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The indexed tuple assignment is checked for both write effects and invalid-index panic before mutation. The probe preserves the source element representation.

Evidence SHA-256: `c6771d4cb83b6b17ac0d30bb5e7bff8209001de95de221a808e9340ea981849b`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Float64SliceSwap.lean) · [Comparison](../../../difftest/sort/float64sliceswap/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `debb8dd27959b8eb08d0f6ded4c069796bba878a4b52eecea62c5d9cc9f9645c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e1eae3b47b21d699c8a8739c867bcb29270217692c534c0130380b181dfce40`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e246d81dfe6897a6eea4dd23f323c7157329ffca1aacc0a2df62edd7f1b27ea`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23f891dc4d5d65176b06db3b738c4215fb7993af054d39592abdc563b495c9d8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `933824a33f2d78fce2ae83b122fd11871c0cd48fb68ede8f4fe9564a3321383d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7620d5ee03e811b29a8d5ef27d44a5d0cb7750d465563ded2e6d33940c8b9165`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `808ea614bf3cfa6e3b26dad88789cb28d0be16662d5d3bc2fcd40c79ae643f37`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8981c4069f9a05bba12be7e38a3e696780e659f5ab6ad0378fed09c8130fc4cd`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `587f88be801a3bff8cc34a488ded1d786b794e10e9558add215a4b14c62303b5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8c59d420bc8f9bfd515e7a69b39785fda7e0b88bf1832e71b13db1cc563fb891`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2fe0bf42bc778e8663a8af92b948d8075eae155bc24c58051161897c1edcb10a`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `793a06f05e674e4970cbdc600ca456d4374983a708c90351fe1773d7fc1f7178`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `420d510943963aaefffa15a2bf47dcd94583119bf63728458f6ef41872d96ce1`.

The tuple assignment reads both indexed elements before either write. The control rejected a partial write before validating both indices. It also rejected canonicalizing the NaN encodings instead of swapping their exact bits.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b624ddeecf1f4c0e6b83a09962f1bdb922a1515bf5a4cd97e1dd2ad7a90191c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d18781325ef9e2ac43b341e9b1173318b8c7170e3923e196f27d0e44f2278530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827b32d4542e5ad26ae747bb0a250debc846ebde8862cc932909c45769f50e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a54d3612f8abf222edc028f5f842c0d65fdfdd9f30f6310fae751483c37bd06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0651dab39c7fec4da6697719158e653dd99194e049353b544d94dd39667223c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bd419657292dc569b50bdb92b5c499e8ddd1c77602d7d743218d50943e56c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c4d2e0ad2a873b542f86e7b0658f281f6d8b1af69f10acaf5f91fc948d8ec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `783197bf6012f52ddaaf3c5c006235966f957abb50d64751da022649b64f7281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d33dd56d28386d0554e335961c046ce2966b45fb7bc1f4a15a8ec7a33b916aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa5426dad770d9711f72ddfd8cef1903b80132a971635fc205dffbf962a457b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292f91c85f79f0068af5e50f6bb15bc4719d330e9288e3dc67e5178d80c216dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd79d70c3601953a18608eb2b3da07cf00170257796c86731f293b2752b43ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3a70eeca97c8878138660fde52bc4ececa6b8c7ea20787407bba2a44862c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecbceb32e90b6ff7dc61f1e325eecaf304a8a31d641f250f0b5c72df920bf508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d4506250ad0313e5e6cf3597ce65aec6e2d45102ae1b573f2556d1116504b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ec80bd8e5c8e3475384ca89164e673727e3c38513cc7e13124042e32b04ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3ae9e4faaefafe4f023a1b719e148ef64622735b7163dc40ccb8787de6ca55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70d3dd5b9bbda4c09d246c7f4df7bf476257b30df94998a0b40ec588091fb00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a590dcfb3e72bf9b65b1a58d0bff4094c4091f311acd2c74f5874aac6ccc0b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `556d2acfc50d3b7ea2364aee5a37eada4a006c48fda9dcee2159cb70f91a3131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b1ffa8d21159c4141728049961e8cd238a5b8d45cde791fd24f1593c7375cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e524d54b1d42d88afb74d01d8d78caa245ce57768093e2ed609efc5abff2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497f3f3f27bc6949d9fef4b5d7d430f2a9d9d070724bd99d7f95c2404bdf560d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b3af752ac808ff82d9309bf03d8a8ceedaf09ab2ca64dc3b404af5e9cb49821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433f00e6b66c2397e2d9edfa22b698a551a962473b479105dda9f5534d8bff7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d8be43c2bf46638e6164d76856461274808329516d1b77374c6acf91e948422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc32fa131c465028685bb5bb7f0b6379b1da9f00665429e1e3736d4e8df73587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50bbae33932f9471f1b533d934ff2d4a5212c298d64df698f18ea7111adcf77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b894d764449fc98799f2ff63fe3228c2fa04d0faaba8081479258b14cb90122d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23ac4358aa83821476bf72d8354fe354ce4d5bf27c0ddffc78c156067a1595ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5ed58b3d30af82ccdc847af500c49414415c4b9a4ff3d1bd136de7a39fdd9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9b63a261df61b6beff58b3bf7ac2c33af8cfe53db84510437150c8d165ba93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d0e9bde655bcb776c4a7050a3d99737e93cd7ce0df82920bfa50157d3255f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1472a85e9def9cdc4cf6ed8148a35e73dfa76d996a48ceea73e21caf9e40b127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c3ecdea5960d46a1633453570104f28f4145e41f46c74aea8b75a010dc362f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc9d1ae5e1c12acde3b93bca18870a464eb750e3f5fc809e094422e2f60a15c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec889e02fa64f79dd707b4b626f45e320817c8c2df2d0546248952146ea24c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ae03dddf014e03eaed8987b5215c833844f6e13387c75a34f20fb7ec19d5a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bed9cccd2c0e808c2c3f25f455a5ae44db74fb359cfb51d218af2421b8552de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8853209185951b78841667f0448fc8460b4506292efd00341f25dd8067501ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dee839a1db68dad79fb30052ed628deb9317f9735973ae33c42c6e0c72afba65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4722e8006c96387e08a350cd3b2f048626acbcc1761ce302de54f435aa3238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2299f593911feb783df576e6a0721a10159221fefd4fb0ba0eb19bd6ba557f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591bc46e9e0716d660a89e701964bf229ac13bfe3711bd27a073ac0a76c0b145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d080283db0fab2e364f2b50eb40e1e43eee4bcd339addeca9fe1fb8dd67b6b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db916cf7c1e78915128f0e30f94291af296475cde3150ecd90d1a9f804b1a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1b6aef5f8e88bf67939c5c0d85ef0cfc7028dec6126b163a7639081cb32a8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d62629d662015c475bdd506f4ad3b508e5e816695da742d049e222f39ab18a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794cda5381f1b12c021b0d3cc40b6ae89d60bf45ce0a729a2958a398c0c61a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad2d13b844b77635c1de71e9fc275214247cfac330465e54a0cc462c0d79b237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edfc8585d8763537e243b7cd94cc96c29350886426608d057b7fd829d072e7d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d11ff1dfdbadd352f416c021ff5a51899bcd47e44bbef29c0a1e052f5598c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57f29977b921356ccf2e7ad73ec88825ebf838032f45dfffeb67f65ba253d553`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a10c5f3357de8cda2b63f96223c52f0a4d66feac7c9b69a0527f2e7bcdf05214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec121e76159e30e08fc1dc25b514af39d1fcc2777c3a54b351b04f93421bbd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e5cc46eb2c0429b96fe02e0159e2d91e72e844c2c209f2adc901070ad3db82b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228c6e1bf92f113cb43d4e4137bdb6723fc8c9557aec90793710cb63853d7e53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a425861417e15e3d7c979b7b6e518be57f321dfe76bbb50c2111b44d7ebc6300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf6fcf1d0748b48fb4fb60b8f351a917f6606f571172bbae7151b91b69f9871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b9e69b08ddb9053ea68b3140b66afb825f59c5f7ffe85ab0daaced8bd702fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ff30e063b4ab52d44cd9859cb51647515827dcb074f138e7f798648d7b4db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d80462e0ba63aef6dc037b7e0c044be420528eff08d570b1e12669d6b30a514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd17f82b7fb6dcd0fc46e40c4383a8c2386374d13898b5676c91077945e47f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f77f66eb64cf17c6a04d47371bac214e81a8cd8ef4a2dd0c7eea7fa7ff1d213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7d1aebdd7f21814ebba6759d8a884f0fc4e91a009e167666b0917ca74a00bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d56d2e2322fd6823c545283bf1d8600dde370c5fa4f7ec4bdc86e43963203e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30546f1df548447133328c422db42d9fa8934b3d09ef5427013b187f318945d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1a5f700d6b6bbf7a3ae64d76f66df163fcb83ac4e562bcd8a517f6c2cdd650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f041e158a161042b6a521f69cd0ffb55fe491e39739251a39d50ea12a5061298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `701c311adb2b80823faf99b3d0e17301220bcfd27b0ef0a853e10d831feeb4c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ad348658e3b2537c6bdbb02d703e1fabad99d91161ec02dc26199538d6cc72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9d41febcd54cbe038d946383ea7fa60afa6f7f302b8b45bb6247831ee9552c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8391a198d1313136fb4b924d21cd28f81577a59802211ecbc57285801774dc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c72d829634b3c900bd935a08e3f9aacbed5404b94a72d11c4e4655848c25a881`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c4cd32d43e8a204c589443f3dbb732bf11089696b5ab3f2b2445c424a6a0da`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `804d0d2ad2d0fe953eeabee4fe4ed6fe42151ab871d4464b4ac90d19351a9706`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea3172f5432bea3d144777c0ffd5f62915e34fcce9f1a951a2b02b8881f5abd5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9281d9c338fc158e12244314b53cc3bad413907441110ab07f460681456267eb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8f7c5503942d169498fa5f442ea04ecde0e7d4e4c74d0b9a3aa4f5e889c0514`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7944f02b7cb32b5a959bfb29ec7432e8a0d3dca2e2d27fc88a137d60c52bacd1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2d5d2667c2521a151407fde22ed071d767b40b5c8896407c4d8348340916e2e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0dc662d1241fe2efb9f80a67b5063d96aeb1d2e69cb7dcf1f4baed1f2515c3e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ced97b10794530231a14837743d3d2a40f2f76b10e2b5e59c494247b4c50094`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00a191f05fdfa0caf489e006f6f989098b0b340ef1ce373dcee81d2e5e23bba2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6f161e60dec25ca6ed63ef91d9bc71e38cb7304fe4a7c3157d30b82342af272`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00656923e2d3ece9d01baa3804c89268a84fff9ea24e56893e74ecc03d9b5c89`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfd9b6135652463eed23215e1eee8dbdccfa207cb531776e8ed250313bcf1d59`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b92c6735cb3da6c633006c068dbd0bd57b736e12024c1c852f47f81e38e23c9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae91cdc39cf6d507b2d203d9ba210d4c07f448a569ef9aa03abfd29cf1cd776f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `610674ca97ba8a3d3f80a544df68af94c0a512e41baa993bcf2c8ea77da1f2ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31888572cd68d939448562206f55114c6c0ac584258c579dfe5f054033566c4b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e3a6bc4ef7f45c733566d593250960fd6c5bc30cbf23640987737ba72cc14b7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e354ddea020bf8cf669d0694ea4028ae98ffba48355d93326e407cc91b46d0be`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8f37821aa4d1d47cb585bb75ef79e5e46ed93807db91924fb1c743d2daaf456`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9e747a38fb3d5f87aa084355849462b8f068d25d490cc80d288524c07fed910`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce8ae99f8a0d1f49408913c0ffb500418f68fa9809bb85b1804952ce1c1c7a6b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72ee0ee01f685c4f0238752551eff545f1773a78e8a1198e4fe9305116c57441`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afa07acc6ffc429feb51a952ce3f915ff7d61c69398f11ab68a96f49881ab6a2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `144e0a9ab3ae9679d9ab9c09b26963f2343a7f14020fed6573b7a60e3ea7f933`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7f2aa2f48b047fce67db88a457e8b6726e7e5952f3b403e6f43dac611a09366`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f583b314bd86fa90c4907b452a13df0bbdda78b05d00f686da933ef89dc0e4ca`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `640c369bdeb3ed3334c7317b0ef8cec62ea67ceee8c32fcdec77008e6fa44db4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a4d74fdbc2d556209b3af9d4107a8c19b7f0ee2a4d43a44350c53f0527b286e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66ac98a5976313c29a0facde9813c8e036af9e60c57fc2336de47f6d16ace624`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45ca5d69c7bbdcd03f43a222de5db370eb01fccd87b6e5d78adc7f36767a1c5e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b9b369ce46e3c25c53ad22217dc289cb74445db27bc29eb8684277ba9657538`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2afd2dba036ddbfc86f31164fe7f64675abf2ae1d2d334f00031932cacbdf74b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01cfaa9277dfd994fce8496fc5d5d2bb37bb0586d7a54cb70e92a3f2e5f7646a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d565be7854fa16eb472c748982f4a3d934142dec9eff13b64b85b97a941e69cc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f7f466ab2624c77b6d34627d4c4ce8301bfff1ad7c0a2056fedc4985ef073df`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4adda39a93f6b79b57bc41ebdb105627eeb80c6a593710049379fa90428a6daf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bfe5c18fc18bb4e9e08b9dc21ac5a2844808b714107644774a8e8549ffc9fb5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f207390c107f4050e64255d15a2f9223520b2eb850fd45821c1e0de59c710d5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff1ddecc4ce27bb5139dd7f835b1239389c31dbb1b1ef1bd461b4cba0476471c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd8f4215dbff06afc01965d6c66f27c7698049a071babe1fa5cc1d1a55f84654`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d740cd8c03aa7314f915703e5fff2598d8368be5a6870920f790e0ea9b5e7a88`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cb81ed1f11ba3beb3b1e2bff9f80aff4ae11f6726e0ce122f1902efc0731771`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6b1c47c2a0eb46386cb1471dccd72787d09171450858242216dbcd97494746e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27e45c85be89dacb9c728b03b99f6fc8effbb8e21c29ae54b5ae5b8df51e98b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae947be72b55cc9ff223b462369eaa698b82928572110d90d23ae59f9587c08`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83c3162981891f65fd1c1cf76fb041720358a0677febfe4339e5ea391574492d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `331da57df6367015a2f13bb67dfa9f91c61dc7f85c850b57c18810392a68a77e`.

Go exchanges the two indexed values in one assignment. Lean proves the first invalid index or the exact exchanged words, as well as preservation of length and all other words. The differential test reads the post-call bits even after a recovered panic. It checks exact payloads and signs on signaling and quiet NaNs and the distinct signed zero encodings. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L145) · [Lean model](../../../lean/GoLean/Sort/Float64SliceSwap.lean) · [Differential comparison](../../../difftest/sort/float64sliceswap/check.go)

Go 1.27.0 and Lean agreed on nine boundaries and 60,000 samples on darwin/arm64, with seeds 17, 2718 and 65537. Go passed four independent fixtures. Canonicalizing NaNs failed two. Writing before verifying the second index changed the first word in the out-of-range fixture. [Reviewer control](controls/Float64Slice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Float64Slice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Float64SliceSwap.lean) · [Comparison](../../../difftest/sort/float64sliceswap/check.go) · [Control](../../../coverage/packages/sort/controls/Float64Slice/main.go)

Previous evidence SHA-256 `12e660c226bf795b54baf53dab460591fd382dc78114aee4fbb491db48ec937f`.

Previous evidence digest `95722aae98679c5b343e4a6cbf36647506a8b99ea9205e56711e95f31920784c`.
