# Independent review of `math.nonzero`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FmaNonzero.lean) · [Comparison](../../../difftest/math/nonzero/check.go)

Evidence SHA-256: `6458ea87d07de39dd795d88b92c7c9c70627cb0d8d77c1903518e24e788433fd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `efdd488f7cdca2cc028ad4c85100a50f7ea0a13861c2a8afb917468dd5a86d65`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fb59499b7886accb342dc9308c1560e1e8d00fce5932a6dba234100ae928cf87`.

I independently replayed 258 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `b97dca04c6dfe1bc7dfd77a5cd1620456c9d026ad42734bf351c0bf8c77645da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7607ff0d1e28d51938d5fd0144b233c05dea84ea87a16b66ee1e43484c48e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503e99f7d8e63f32fa9e920f713574f10f25e99b38920f4e4fb369dfa2bd86aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24352eeda007a66bd1aa0f34c6906978cc2a417707314ed7d38910d9ed9a4f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2355a246d034f070d71e2536e0fb035799560405d14f38cca0f818b56ad0f37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec66ec0cc161f9995c75c29f098c916831727bae57a3e7f0994efdf70f79a513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e831060c0f2530af1e218aaaca0aad0ff60ae7a0474e9a99791b9d5eab6a651d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12fb4d05b1443c628d1e31cfbe530a0a091a6472f872883cdceacc60f7a72ddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d332b90f289b13d1691dd311a2a4b1bd93d08df97c398a7ee0627d88450e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe008d7a3cf98e15e58a15a7e81386f0d5eb0c61e63ab118cb4da68b24290af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f250221d8c2533b2fd57c82100d16cc3306645c96ee6c226e13357b462455f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18bf575f63ca5d057f9f310459c5c4a84229288f38740d3900f76cefb46a329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d20b00cbcad751d0fc69729b01ddf40a0d15b1404651bd11b8024662fda0099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec20cc5532a115727b515a2453a67a2dc0a35379cb13a37b43aec1cde79dd97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95729e2f4367b1801d53d650f1d158ebc2d939fc01e7017abb6db04dd3a442cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de79721131584516dd7a1b3a29aa8e0e4b530930e394b3d7d7258ba983f9a2ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff92ddde00fe5a7bee2d42c7190568bb6f026def114de9a86202be2137b4ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c0282764760ab024eef91044c8614790c7c6611d9f581f01b7c4b537ff779a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c01cd2a70fb6b79c636bc23285fd6bc3d14aca4fe34a26340c683b30e9cf53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0ce6495cb93f102400cfdb90c38994ff71e19f40ac50730cd5a07450ebfae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e9a60a764ecb8388fe20916aabca1e0492daa223a6384984d0a941445c1c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eac804d473d6e646573c06fa87dc5bb9aaa585f840128c190fad8b47ebcb727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1f1dd52fa3a95be39e9cbf6bc955f171c081cf7af1015d2a6c6a471cb10be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec29413a5fcaebe7a3763cd0fcb2512e177838cd8369ad4447b1050bf47ee0dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02793fcecc43ef3d636632c8e686d18b808a80f00f2c5138ddf53bffdf93f026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4da71aa3f2a950fed444a92e336e9a4335fa2fe67ed0769d98c5fe069609c321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4612423a352492fb6d5dbf6bd9419351953dab45d836dc9774912df4df32e03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f87be7a941b249916115e83d2327a15f17b3044fcfbe9a6b468af3a5e3b457bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6d7e20be4440d53928f05aa827573327d14bb286547ae048d3e3146a61cda68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac960ef1d3b0072ebca3971dcc06182a3191875b16b24af456c9cbe2893c2e79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `229e943c2ec2775247636f8878d03c8d8c0020eaf21d9cbae4dc32d544ffebb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3889646df99ac9f6e896485f7dd53c7fbfc11f31f4d4c3eccf529476d14b59ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38982b90bac9d7cecfbe76cb10803d9d85f3a8f868d5d51ffe2b5a48cf9567ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `335ed14e3702debecd9b2daf64c9fbca667e1d3e42260757ae97c43e748636d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d4d4b0775d50b5c1deb32f229d67cd9dba7a37d7f1d2584100f277adcaf3e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `043623c24dfa605987ddce85c1e4d5274752fe295180b4d20680460891ba38ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3871cc9ea69bf96d4ad6c20823814bde5ba8dda8537785bbefc0aa0d582d1288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f07a70545b5adbe649872da4ba3962f2f6fb58153e952e3d253d71e1b70367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3adac322e1d69530310f1e633fed9febfd180e5a8408ea53193300b2544debb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e236df47ea58c6aaff8142ed2c15e8ac9e20def37a82049c918f18899b9341f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `743f373c102b1653a201af686897cf1cb8c0448010e68f95f4187e359b8a14b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d32b78f82a1e75ff940912771014dfcf05dd0c04c841312f496b1de52c15e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19ef6956ef04693f61dff6b39b14d3159c204c4236f4931e63172952aed49f26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585f0fbbe7094857a638d6016ca028e48d3681889ce12e2e02a98d89e8677682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13a9ddecd0239049e9622ffb40ae3d6c069e002d7db6f6cb501dc7a1234adbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9162ba6cd6fa602d2a41f749d99efe927775887aaa7a840f589110f4850d33ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3641b95184e0c83bf63db29b384c20ccd0761a26d8b4d0f62bd72dbe2f889436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293f67e5b33036e0659e0bb9514b94e80e29feafd6290e0fef77288b72c02d95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05fe369aceb57d93b2a43948a078602529213f98f41d26ccb8205698731ebdd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7807162dd4f8cbb0b9079a6e2fb6cf9de2a5821393813be77a264c1b4d5dccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ccbeacfaac866661331adcb1d6e985fc60956a72cbbd4bfafe29cb60f0313b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8bd992c395d8eb15bc6158045888d9f6534881112e391d362959d9d40638da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220270bc6716fe53cf104d2a71931ac73a226916a0748bb0064c8e0b978aefaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b10fc4f64e3858705f65a6221393e1dc6171e5ee877f5448ae75515e35bc1d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e91812a90b0b00034d83d2487491088e049229ec4c43d19c26bf5602e1de72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001127f961f932a43d4df81d78155334247a7719ae6520bfd2482664aa315abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b7fa62bd44ed36f55ca49e8ef10b401bb8347f68b5f2f09dd14d9639bbd289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b35cdfdfa493ac2025dcd9cd2d4a387a31c5c377f9e5fa06d3559b48cbc3783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4385dd41663b3e1d839d3f260de635b5c6b7a4fd5d54e74126b0ea54de1e0f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd053f088d72490703af70a1a4c62b913fb2f93a7119c14e56cc08a4a173004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d921e0ce01685f62952c2335a69a32f8ee9b3b8218cf4177155236bc65db0438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27ef43eade921d2f8b9c6b367cf09a1436f288a19c7377d5caf420924ee07dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31af2878323c09ac1e46fc58dde78def4798e4ae258a4b70340638b504aedc6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4866d1867d2717b986ae923631c1b1198c1a3889968e141a41f2f43f3794c516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dceeb096ba3dc1e125459fb47571d5400d43b4d100edcb410f4ae1030e5cc5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b77ceb63f03c4d09cfa8e4ee1a6478eaf4fca8adeb9f86d6892a494551d1041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24c5db8ea621787b8e16565318ee012f0f5830be39de070e5143d96687a79bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7bb2a2707c3b974c1399e90c58281cb7de0a2db57f4636531f10ac2c9b21c1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb3f8dc931978ebb7743a38b702c02a93559af262d888bf0698f3748887ebc83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cbe07cd2fa6605f291b6453052f9dd9a2aedce1c9e2f31f7b1275f42b7c079e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d61728b9c108d7c47a2dc8f8b475c9cde48cb9ef281ad139ed198a1faeeefb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3924f45fe3abe5bac813377844262a15ee824bbe112c9a70fc226ab30601dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e037454227d40d090ed72108c5d35103ce59263db4e5a15aa0f22ebf1be0b651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2942294c002a69958335b8e989161834214c9240fdd39215fe95ca36307ac01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e5ed707e3dcf7a5a9e08cf489374e5172b03ca65dcb4f06cedc1a48ee3a065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee59822db63716a56400ceb9f5a566de2f3fcea9ae1537cedf77c2d126c2c73`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a33cf3bb16abfd6256a54021886f7f7611fb3b39a89a576726f28a66d2f2e803`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e8deb3d635a2fa50506ee9722fefd130a542b1fd67e4ea95b90095fe7c5a21a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f99c2b54c0919cfa3cb592d75db9009e461354add045d43126ba32dde1edbb0a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `457e29716c67c7376f28ae9e8e89dc35d385c5f100ae7ff4def9bae4ffc1f0be`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e31a0ddd123137f26b973bc2e560545a608f8801795a0b96908dd456623b894f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e957643984e35dd9b3c61ba77fb57968e51113ceb54cdd9ec15e6fe46e1de4be`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1343d4fed0aed353aa2a6d7eeb922672d9b61501673146f4b4409e07e8f7f0b8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c9605ba9c70878ab58b2e41efd292c549d7215c05d4b444b352f41904dc898a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a1bda94773754df8bccea20df1d889617c85f99e43736fefce9ef9dd08dddaa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d56b37e5a8a3c931e48e34d29935c18ece89ff4505788591cde9d571a8ab72a4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1cf9df65c18800c896bc85c568549443dbe507f3e46ebef25ffd27fe9fb15ce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b81b2cb36e660397964c03879ce622d062a42cb9a2827cb831b6846908150a21`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6cb874e931a3ed902b37b17bfacc72242d1e260a8c7c51cdb7a7a53f22ef4c8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c70b33eaf3739513f688200d0766df63269d420180a0abf2023ee6692ed20a4b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `119d11d5e2e3c66f44956b3c22897f29aec3a369240c05f5f8d93d2cdbc2f6d6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b009631434b7cb68c5287dcc180d76013e235d14c8941352aa392bbe42fca0f8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12cbd5b6d63a3f53a97de9a6abd92d7600479813f1c7e7bd0cb0602646be87d2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33e61df0c04351d0df69ffe9246ab0412f2e21acff5039d1d20d499cc4e943f5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1ffa6e6e6a54cf63874ec671dfb078680635489794dac3763ab152cd709cdd2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bff3534c06381abe9fdd7f33d3f3ae5e948db499b49c137118f5bd1fecc3e09c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59150758ab109c89b464b11ec4f821a913cf69ae7ce7e78a76bd67411f8d2484`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7c649270c38771339938d11394523b67decc7d30031370fcde723e7ec22e8ce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa03bb8d5865b73eaa59fd8e7e211208f498d48c3eeba0488549b91109235ce0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48f888d2667eb313e0b51ca6f7fef5e82c4d64515831d27be4a2b9ec5ff2eb5a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d379434d404c8988302621373bc8ec556c53a848902816dfccf2eab4b85b484`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f86fec3eb3ae10eae91ad5d36a0d982b50589b5715bba480b1faef9f726c25f1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd47268b167cbb893f4fa16a78836fe216640439203321faa902a37b6f1ed440`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cda51e3f3eabb1b1a4be7a1a6ad0aa67a9a513b19c6a373d4a812db11be55ec`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc800af88796a064d17a98a3f2a41f22d89a10ecdd3c9fb2fb83ab4196da10a5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27442f95a1f780be50e36660843af57bbfc2c43e5177dcd5ab9fcda48592eefc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be0f2b7af99cbc649c8b5e099f42780c69998d5f3ffe0bd93f6243daa4003ac7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b556a61f7bc8ec8b7d24048b39d4011f7ebafde7bfc614f021cd37fb35cc92d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `744d52779499299100739e11f2a002ee536b36bb0a9b8792b22f99c0e662bc28`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c4c32649fd3e9e5924b2908dc004d69469b1820afa13bffad96deb9f6fa76826`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b1826e0fd3ccdbb6bbbab5a0ad0c244d62b5b78de204bb5d9e1d588bea17accd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ee4faffc12924449fd0e5a6191c1a923b999252b757c857a7902c64041a2d9ff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c4f08f99759cc10853fbd32125df3771058a63d5aed3ec634a0b21939d085a07`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `95a1df6e99c339e8f67c0edae6d7b37f0ffd5b328c60ce3ec2e93bb2ee6641a6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `121a126591e8cae7423462f0b289a5009b731927b00d8905cbcff1be3ecd7ca2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9550906ed93399e0216634f11063db9a2e4e5ddde79ea5cf128c84dbc3c66d91`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ff54e7059d8fbc3b1c2dc39830c7f485190be19f229b30c744050ea73bf7f47d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e161fc0b9f4d7d4cfff6517bd9e3643f2c0eee45f2fb35e3ad3a955b5bb57ced`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `eaf9349278af7403599e9feca4d18c52d4ce8c1921126f55c2d51e04bf796551`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `49899fb3708e4dd5e86b5335ebca5e40c4fc272f24105f77b36343bc64b823d7`.

I checked Go 1.27.0's `nonzero` in `src/math/fma.go`. Its live branch returns 1 for every nonzero uint64 and 0 for zero. The Lean model implements the same test with the zero case first. Its theorem relates the result to the documented branchless expression, where Go's shift binds before the outer subtraction. Folding the low bit into the shifted word preserves whether the input is zero. The unsigned decrement and top-bit extraction yield the zero indicator. Subtracting that indicator from one gives the nonzero result without underflow.

I ran `go run difftest/math/nonzero/check.go` on Go 1.27.0, darwin/arm64. The private Go helper and Lean matched the branchless formula on 258 boundaries and 20,000 generated words per seed 17, 2718, and 65537. The domain includes isolated bits at every position, zero, and arbitrary words.

I ran `go run difftest/math/nonzero/review/main.go`. The control reuses the existing overlay and checks eight fixed uint64 inputs against their concrete expected results. Truncating to uint32 before testing fails on two words whose set bits are entirely above bit 31. Returning the input unchanged fails on six words, including input 2 where the result must be exactly 1.
