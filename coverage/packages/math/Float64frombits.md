# Independent review of `math.Float64frombits`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Float64Bits.lean) · [Comparison](../../../difftest/math/float64frombits/check.go)

Evidence SHA-256: `21eeb5a8f21888f51422fc8ba6db924377f57194ac1aa5c4a05fd1760c4a7085`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `08e2ce604d7bbfbbb1ed7b4f208c903fffb23b8f0c4ebdfa30f138b3a3d3822a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f6760fb300475f7410f268fa6d3aabc4f584bccafeae4c74fa1f25a63d539048`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7d031a5c2a30f1d38092bc19cfbc7124e18f6e36390725dba6ed1c38eba9d0d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `37c15b6c9b271adc4969270fe8600a33ebfb9151ace964218b04522de9e3cf5a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `82bec87cf33e7eda613edfca0bf60ca339485dcd36f502a5a584e6d513f19baa`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c805bc4a0c8db437fed1e93a1bc783645011f7d27e349182cd03fba15c4bae44`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f526c1c743384df031c5e0c0d397c9d10902ef0fbcccab74af465a8ec60d165b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `121e0940250ad5457af4d1e215d80f8eb5ec4f3557fe7e857ce891e2f7fb5679`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `3c54efcf7e0e3e8c40d9e64f6c6a0b494153758e62a7c950f8c14a89f3abe320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0571daa5d568618f63725bfb2b1a75f5725450d96c7c7d955c29ce7efa2d5be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5714e42203a44588c3639e175de903ce52144ff6332b803a0c8a3656fb30673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b0fa48868f00df3696f0af5567d97a343406fbc22eb9d22d1650b208d1991c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bab21638afd2c3a3dc0c7a4cf122bd419c7a51b5182869aa5b7baf5ac27483d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7879237f1329caf42302b64cbbfbf7a8e4cd4f8212bdc7f10165a01e96c4782e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f53cc2b9a4f4e46c486f6c6ea991ce20f4c296a6fb3bc9e92e2d8c8ad9d159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465e743ec91572a38bea3738feb481f267844eb436afab82e816966bf5d0f6a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc1f2505d9eaaebb5a36c7c8ddae1cb1e43a9bd61d5faca8514e3b34cab7ccf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d09a5d2b82955d8b6732611e4d004853bcfe042d2057ed59d62faa6f458866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085fdfdb4c594e57fa64d905a48bbd339a92a37d967b1939f75038faf1ba10f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab12d82ab0a461b5bc5496498baea8ecf578920164a7302216e7c27ba5567735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19089c2dccbdb1fb12932b6b5d763b68406086fd8d7d78a21752b6f05184747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56a07d8c6e22077d83471357bd1e81b00c4f610357371ee44f748a083aae8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a45affb1e5d47fafd798d7c9034d4e353d61d4375987be1bc885c5f697ad22cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d02572e8ff9f79bfd012431f786deb7748c3d281a55e03cbec5d92b7448531b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12723743d75c5e289f07667384466145b0ad63081fc58065ab2916ea2a2367a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `812115f0f4a6871cf0ac49515f27d8b444b53840b14d8e96f757b415183644d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a106dbf964d81152ee596b970b6814eba80dac14b94e407a934f0e2cdf2a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05112e46fef800981d16863e5bc01fc32b2e42871a10edfb24fb3acb7b9b24c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f640c27be06099ee99dedc93b317d7d3cb23c2f55b961dc91967cc292ee7b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0578b9d673c41dc6b06042763dbab984acd37a297c2c68fe71e1a65e6cc28c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df953df61b5b3ff88d5c08c43493196703d782f6fa7fd6025c282223f7c4f739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0230f6b75e707b0cfdaa252140444fe4fe2855c66fe338513506c482eb565f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70f454c0b8836733564ae8b210a43142674ae9067dd04d811b41c92a0d015455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad47b0475e2fcbb6ed98e5b36da0a8136f49860f20c34e9fb2e6ea8142d67abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8dbba4231996349cdcedadf55b0a04d445d9f35d385fccdcc3a5a7eaf779a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f078a2351bffa47d57f3537dc9e971a678bd9f9e4cdb41c34d35debb79c6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227bc5d48ba92e3b7531b6c9e9954afa6bd72877008986d7d0790f732125fdac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c479381db77e21d7635d99c40d23ed1a6510ce1bc3dcc00110efaf8c09906c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9d73924c3f1737dc62bb689be783f875f9b2c1774df0421be05978fc208642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdae7f48d895e6aff15485e8ad4053c30170970d486efcd1aecd7e71f7c7f87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec0f359153f7ab7e5745465bbe5d4d804ff149387eb10b2f6f78af346be79df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b07ef0ad19b01e0d9374249baf7e7c511cd36ae6eaebd3dc93baa6c8327554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c139dc4199a1c66a8dc9910817f840611173d0aa4247310409fc44902ffb83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c3f23ebb2c71e2c0377ebca6b5378d6ad664150af22d90ba25bba5a9b09818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5700678268bfeb94d27d7552f5d41fd7a28e5e701c47093902f4392415f03302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4946f997f0e8b526b703995e957a42864bc12c2d1b39d9afffcddc6e3ff9271d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ebc7e3c3504fb5c3355ff5b302318e24beeeedab24af7dcc086bf4c65292fad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b689185de21deff4a6de0591ca3fc12d82f002b5aea3d88324a290baf904f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba008130a01ad621e2d625f54ef0c4289820cd8ec748eb10351453be292540e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43602ab53950283ca36d456d02e73e5e4cfd7b37d13f5bd03ed047c96c20e802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f18357522d864ce68f25d24e5df5b5c00d193930ccb3517512992b609d4b348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dbccf753d71ca807aee50001d84064eb0eeb0be9d1f2c3134ab532d224a848f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff57df437b37974b708788c8125c77564382ce6ac429b3a739a873c53833db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3f5a8931546f665613e613712c899eb7d667a6aa8edb235f94403c5f4d22d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b5b2b627ed8af1b49e8f92ec1ba2e84ef91e4bc30af529c977ed49f27f81e76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d5cda7b21b44e82b5d1828b901f38fcff150d9faa5e7c2525910c024e0ae18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb2f8a86895ff5a4bdf38c9797a58da7da3c534f59abbb973d5d2683d676c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d44705ab7f8c79ac2039efb2ed4cd96d0e62f5fbeb3d554dae6247ac14546b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90f74a350d163cee8b8edb82fc069808bdee52ae041af47f23d9bd630eba8f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b01101b0cd44be01ede557a1e288536373a3ded867b9b8024f4c8069d880b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff19364a79d59b707bba5c2b09bcf2a23091015a14e15fc93d134ea05f1cbfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66992e740fa78eaaf876fd6d74a65926cc4d493a1ac0b918594183d722b27935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b704538eb777e69a5e7c28567aaf456ec60697b5cfe49e57f9ff454001110d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `271121ef8f0b7e162e92b1269de8007924c855c7a7a59880f3d18a52f8558063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d875230e01627f7528ab36f40ac9ac02f5eddb3e20f0d5d8ed0fa4f22aa192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c269877c1e93d4eb72adfa332bd7e59fa23f396b61b82006d14f751fde1a185a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7753341c908fd72a7c0ba36f47da8bf357b03deec43af909022805ae1c2b056f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f6cdedf2bdb22c75c7b5f1082d93045a6e643d4d344dad2cf1e2eb110dec6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `531ea7c777a2431899222691c6eebef6f92e3b3319768a9a7ac704cd8a98df00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e83c386ef3acd4bb5113c0a5473483d0419aa2d2e35eff35f0bb4a31525236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b67cef41b83441ede36c7c4b3effb3cd9658f12e02003de3ea46cec9d2881ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c859fd3be6394aec7358b8e70c7d0c4ee961d2aa16387162665b1e874d80bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0395a8c3c3929e996b5b0fc90c4ba15da17a92d95b1386b714b757a3c4a465fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e30de3f1488d8c066a702e1d0a699b77b73897dafbd34964b9292fa0a51ce06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf4f017260a7b97844c0dad56ac80fef559da683f947ef9bd00c56df20511b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc238190c4e59d2a2c3b5b72179912b2878686ea21e7c8068c6ed081dd0ab64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eba0d2b01adfb72ff70da38bfde92ded8ce4d389c8e385aecbe708c4ba03665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba72b1aa14f5696c46b0978dcd4cec5cc385dcfd4b6a720214ec83c8e31bb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9b72ce679854275edbfa4e92b0852e511a30efbfa7cd49bbe9e6b462cddc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `397187afd27fe1734ed694d59f452f28f16615629079da5edf69e643d4e860f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae25fb49094e76348ffce72c734c493f0a108fa9356bdb3b1545c649e6bfb7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc6d888e253ae50a72fef13cb4ec01bb57661aec38bcf5e3826ab806930c4cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c7bdc52257296f24e6ec002ad81b3260a92787a1f4e031cfad58f2ff5a41c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28d0eac4ccb10dbab88f648ec99893dbfeb14830ca320c7db70b78cd180a96f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47f410e039a16b1036c82f81d28e6f2691bf116c482bbef64d017203c8c13725`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c53aebc4c6566cf742f585400609ebe253f8e4d3e49e16a2eb8ca7c4aff31b9e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8b1e43e8448f94b02b78bf45d9e2abc3270fa3d24d83dd2dfb1152003dcb37e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14c4ead478b986603de4869117ce303965b3d4554b36d5456a7e32715ee0459e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c79a34108a49c5acb63cfede54a136645d93edb22b4fcdb22999620c5e99d88`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e599ed57cc0c8369d449672d8caeb84502e96f5d2984ce0b6a37f681035c2cc9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34f838559d2032164aa14749edf841add5e3d7bc110276c0da2a08993a4fcc8d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3148cf1a889153970d043037a3ab4ec64cac17f589a0d05e41050d01ec0361ab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ff294c3673ff698bc1be4c4ecf29d4a3bfb8c9ab65f57518040b9d2adab3d70`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0397dcfba2c50b28b68aea37087b25ca17f78e642cd6c19a678b1f5ed25aa240`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c55f9369f4c428aaec65b96731485620dcbae1f1119d66ce4867d1997a7f3872`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4647b9449e7af9ce3a6400bf2e7870a79bf2f9c04836476ad235cb821d56b22e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c7232f2cb2cc5f7c2741bfd7eb5f6feb5d38a352b7e972d053afabcea2cd44f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48c7b7902e354b95c68e7a79c78fc4bd6f2d9da372613f61e72fa3710f722f82`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2725a173be6e7fea6cf4199121ed648eee4ba16c3940c00fdc03d6682f8637b7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `020dacdfeb4c9a4cb47dcb16efcf350a11671304cfbdac21f51f0460d086346c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `373b6b6b5f452c78780e0ded60025daf68a6b2cd325d483e4bb327cb01b787d1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb4dbcc8588e859f1ebd4560b3b472f52613025b129d7cbae48c57981ae75c96`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0d501eaf836afa6b3261e98ef89022229e393ec0c6aaa6dce3322925e5d6447`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ceae867754e71216127615d0d78171d6b75497812ea3b4e4e5bbf60935b1c0a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `308634b37dc7f1edbb20a1faa7ddc3c7ed42d943c52285528306bdad61ed5861`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ed852a5bc66508a97467c5337c702af2fda86af5a746462af854965255768da`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42a10f16873cc4cbf862ae3f4fb08b72f21cedb7b7c9d00d5618463035342a23`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40b8aee7b19df94224db0a640f90529877d6f8af9623424caec9c06adeb9242c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26865624c142f7dc90fd9b6dcdad8b0932edab2d3bc42700012bafabff641257`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f77269bbae6c97494e438aaaccc85350a9f8e6a5ece6fd4bfc9b64c2d9644134`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4fb5f05485600a57f3734730ef162fd25dd9da8ca111b0051c6104394033d5c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c48cfb7be22847b25e2372bba039e915757a692393700902397020223fa3accd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d05e8b1f3bf40b2029d25dc728ed0a2dab1e96de62744b0db6296ffdb2f65cb3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a38a877f68f8f142673225b67e49247fa878018d1335ea09b601405396ec0071`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a8db8eeda937b68c30dcb261325e636e5dc47b13d755ad170617423f4a9d6ee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `713e6d3d152db94705651884f13546a60c721a561e03a96cbd5319712e334183`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ef0103666f4fbd1381c407a38daf45de2437b910a3d2b7b3c04a4c706aa998f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa3fed1fc6a25d4b99b5864c04e7a66c677a3ed9b78b1bd65ebb14c53aa69362`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3fc39c85b84d8aa119e3566da37b9466a62f5c8da4df0e0c25422e1b4c7c435d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ac2bccf9608ff00747a29b4d8426deb3f66e9835bd96818babdf927bbff9b0c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `67edac590da17fc88726abdc13e776c2ed2a804b8602adb9209c7fda3f307996`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4a2a212869e2c02f12959f45a60c7630d7afbb85c7b61c66e9a76f4f3f9bc155`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `abde3a0a6ecb058c0108455f53b6722540dd18661dd2b9e2f51632759b8a301d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e59bff2f9894ccdf4be87094485adac51ff81bd89817ea093485c6b32c02d9d6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `46ccaf38184c40cde1f9c3c09bc2bce0f42e8590cac6732962fdb590a5e90baf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a1048b5d65f9afa3aad86ffe9636855317f718b65d41912f5abafe9638cb43cc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9638c7307c1dc5f30f906057fa01b84d2d50d60dc75cd7f5a07c77fd3d61832c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7d7fd5b3d56ed011fec1c87d9186b4d9d281a1fc7c7b527bca1cd2d934b18e19`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `63533fe4a24fd38b5f3b0b5743b7d708fabd99134f1021f355dfd08e888bc93b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2b4191f28bee098457cc1dde33acb4f7630855611977bccd186f7c71f9f76ea6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `165ac0827c09850b329a3dabe99e262c7046b66d25ce2343929ad6ee850ed6a1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8c8bd419a6077f6ab965c0e5e5073da7a0eceed069fe92817e04bae0078c12d5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ab9e759737fb3c252f34f0e94e6667fae6912d26673703cf976b8431d0d3bc6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d0a201b04a2a4aa17b88b6bd47114ad6774beb52bdf1c3b02c1ef7f38e02518d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `610100d2fcecc981ac77abd13f60334cbc485494b207f41ad656ea82cfd75dfa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9512781cf6656f78b51797013a6af969db42a8354488cd211b5808b0d3cc3763`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4372baee050d6773f8efc5952609b88709a70256fc84820d94fdfae160ab1adb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7941bc62eb1f66102a0dd2e431e4af43559653f8289b88cb59fea2deb6dd351e`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `7ed2ca7bcaf05c5cfd597f7ce86cb7f789929b4dd19830fac8b0d3af7131b6dc`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `41d99e8b8ebffad003e220ed2bae297862b9c1638cb61843034e1f239d921faf`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `190001d996a4a11b10ee9a5719a974657792d1d4a7f06d5d73fb7c364825ce02`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `4811e90437fca4194a41891b11223b72871c034f327c9e9f94576ea536d29535`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `2c094420fc99ca47af543728a5c2b4b4169b864b400dc45843a6145c56101cec`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `9c2884bf3f2062d73a68edb1aacd4bf93e1baabaf432e262f41156b351944f40`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `31248c1f7d595bc19f6eb7555114b8ae3ab31188dcb60de4feccb18266726921`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `af8b7b6d6609c3587bcbad9fda2cb387c4d56176273e8d91a52814b6ece17ee8`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `de6cacc2ea4d8e14d0d682c2dba13feb30ee156c082cfac02fcd4d878c1b8dd3`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `37171bca2d31c449d02d77cfd7e067981d86746ea39ba98a7de90311501c4612`.

On 2026-11-26, a Codex reviewer who did not author the model checked that the pinned pointer conversion reinterprets the supplied native word as float64. The Lean model represents the binary64 value by its 64 stored bits, and the theorems prove exact preservation of that word and the inverse roundtrip. Native layout and pointer behavior are tested. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/unsafe.go#L37-L41)

The driver uses a native-endian byte oracle independent of the two conversion functions. The direct comparison and roundtrip passed 60,024 cases per mode on Go 1.27.0, darwin/arm64, including with intrinsics disabled. Samples used seeds 17, 2718 and 65537. The independent control found zero failures for either conversion on eight words. Canonicalizing NaNs to 0x7ff8000000000001 failed on two words, including 0xfff8000000000002. [Reviewer program](controls/Float64/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Float64/main.go
```
