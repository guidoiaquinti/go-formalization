# Independent review of `unicode/utf8.DecodeLastRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `53f83928985530fd162330e85ae6c8e7d7a8271d56ca12365238986166eee212`


## Current independent review

The theorem reduces the slice decoder to the string decoder. Both choose the same backward candidate and retain the decoded result only if it reaches the slice end. Returning the first scalar disagreed on seven controls and rejecting any invalid preceding byte disagreed on one.

The comparison passed 65,807 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=DecodeLastRune`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeLastRune.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-last-rune/check.go) · [Reviewer control](controls/DecodeLastRune/main.go)

Previous evidence digest `5a3320f3163e647747bbcd050cc9d1dc7a7d7a545941fc017068b2979a8bb623`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeLastRune.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-last-rune/check.go)

Previous evidence digest `4a4c8babc732211d00aefa18c0634329489edf8ec5acc923f4f61a0fee133563`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7548f535c61a8da6963b0ada32bf308696108bfb1ab435c6931436a79f78a67e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `03211ce98e35c72340f54e72639af5c0c45749ea13d1e0d4f41d549cfebe5a56`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1596722e589cf5c6f875bb12b070ce4d67fe4d2dd48c6052a5717ced8678054f`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `93c37fbaf73f327a64426d6deb93cda6180a6b34851789f9ad3a4830afdf5716`.

## Independent review, 2026-11-28

Go handles empty and ASCII tails before considering prior positions in a bounded backward scan. The candidate decoder must consume the full suffix. Lean calls the slice first-rune model and proves the same result as its string model. The forward oracle checks actual last-rune boundaries. The controls reject taking the first rune (7 of 10) and rejecting a valid tail due to an earlier malformed byte (1 of 10).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,807 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `b39eed473e0d51283285b43cb8bb7177a39d225481a0bed90855431b8d1128be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d3bbb2af871f31e20e13821e15464c8851784fa6916714d4d866bddf30fe50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129b123f3adf694ade600d3330e8f7701c82bc50379795ad59d190c1c81ce5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7942a411c83001a64820fcd0345d0f3b2f8c2343cd7d00c261211a2aea0c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef2f7b29ed59da69c1283642f4fcf9e19187ec22c71d9537257c16c419019b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e78ffe838bbac086f5952e2d57f6d9953cab6aa206b81e45ac168be06637b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb6f8bf0a92472748bdaeb78be83bdec2dfe1433e4be414c47163174e72f1e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17136610f1c7c4dbe80985cd3a82f45f4ac15b384b751478f88c997719e2820f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d40c4d771a0f1ade36f31aaa3840fcdefc85e2bf013c72bb6df95fb62f7e07b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d75e935c63b2cf4ebb030575708a6ea8bf1373394b801b03521662ace43996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66b67c345aac5dc8eda329feefd001dadc086be4ed2f51c88ede562de407f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8dddf1d71019bc3abb048821434834a5066a479f60071f2b1b0cbac6b3725a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5997cba4becc8f8476b38ab37bf6694570841a60d3fdf7542102d434dca33487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0411a50ae9d5aa0ae9cf85d96aae9fdca35ba6e739d982413b10169b5f4bdd66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ae4b3f85c3731021c9b2d1f6a2b1fe2ca4b3043ba3b4aa4e5a6009b46051c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01bfaf24ba5239b26f434d58b8377cb180a1fdf4c0b93f7ca5b8c05953f1811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b984f4702eaa9d8861c54758d883605afae4f1c30ff721e5fce8af04da3e8206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa422d861e3ebce3b7b25bf47c416a567c943dcdcfa5f9d9111663d1f20a06a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a92b955d082fe9178014a879ac31947ef300740750e793f541c01b05af8cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a913f4c28dfcd11424e9ae5d19403ebd7c57ece3317489b75dd277da4b1cc53c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `289b1fa88e9c3fdf5798053354cf23ff7a854c7394372d98ec89c0a65ab76ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `581418696f6a64f90e4986a1145c0d42ee0d534a00c010c6436ccf89c5be09a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b98b3143a67fdf5bd0b4348b8a0c29f5c8f60f1a397864baf7ed80b738496ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `624366df97e63ee2bbf22af9588f357e9021872c4a3bc911f2f0be78802437d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1b7bd7d4f2270f6ab4a6eeab98f4d12b9454e9bd8cd9790bc12cce096f5120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0fe03fa674379643e0a0bc1505f523c3b7f4977fac8fff0cd44e3bdd09f3a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd9fad8f1156a6240f0fefbbdd620af83ae99c8a13d147834ff3e602f696523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee38dab494799b00c32ba8db8afc8217167e2078c23b24f59a1dca6c7bcfec02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22766d919a8578bc190d2e5b70793d2c0c153f665a10c8226fb2e66f847af188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4811ae99309ac2d0503a77c115c5ab09383b3983079ac5e8822bde5e281c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41bc9fb27cae2eea97893f12acd097373843bb56917efb8bcb116b79ba0650fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a8c46d6a9ea5ceec069d54cbc6831472d27262e0d495faf3a534275413d5d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac7ac8675b1d2f178172a2f321a783ce1ae61f2943f135feaf086d89000763b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac68e45ecd61608d7d2efcf5a7179602ff442750996c8f1eb7ee1c1a1bbe8479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681c76571ee3add0c49e8f9915b599597e2842cb4455b502e9fe303f6ecfc885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa8d55548be3a03b1569bafb05b009b10f2767d9dd027cfb07cf090c8c2491a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67cf4d09c50089899b27b2adb555e3f166c463d70ea688c923c6be715107fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200cd806c13b68b32ffd0bf8f837d2b5b3a7f3451504bcbd7156a9753b683e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f371052829a743063169a9fd5c9452a47fb4ff5ed278df253ab760e8bb38a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503da7c37cf5fcc8eca6ee72d04965a3b8366554e5d8b7f530ccec336b54f7c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e3c88efd111e19afe50878062d274a2385aaa224323044eafe4f1a047fd655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e459fed05f1d52299709a628dc8487836401629ec20e27173777c5912bbacd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c436eb0445cbeeb5017c34069d102da2ed6712c6d29bfc719524a582613c2bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d46aa684311911baf73d64c2f791b76229ff9dd253116d546dce783ebca5a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cd028c9af5539d3ee26135391b9e7c3a00d2b602764bbaa12a744b43b58f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e0fff8503f15c6725d3ea37bd60c7c42d02222877601700dfb71ed81854bf5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8597f835a26e76004c4f8defe2fde9a5c404ef709c79e64ec8fea2d75f2a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5da708bca9a3d8f432ab3c9356c3d4405410026caa9f754a685ce0044bfaf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cbf5af16292710beb3254edf77a77c351b79ba7ee90b8b25814cf6a989f524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43767dfbdbaac9b539f3e11b2b26249592cbc2abca43d8ff4819076fc454c351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e27eec87e5a777f9c87a0ba29fc1122eee636c2a84c6efd0a2d5718e41f661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdff7735606e0c3d8de16fb0459d15461fd5fce7aeabc98d1b6815b76b6b54a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6040370cca1e6124bf08923c418c7ea4d8f2e926ca8a24e4b33b54231166606a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546c1a7d83d6d82de2db947df59f809eb0ef081058c60fbba3961e89864d86da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f556c4da0b47fdc35fc2bcad70409ba1443f20e0d5b48ec827d95e5bb25de300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5994cb431960323e18280cd517d5938c6fb39e163618cadcabf56d9021e05d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `731ea0ec770fa4caec0e2f4bd990024deebf17ceaadd1b4e4f9109822885c64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e06f193cbe5986506aec58c2c9ddf7e53318fcce3e71fe23f373f0f6ee5c98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a78175b58a0cc6e31e140d5b38c28aff92b9e28b8ceae542d083b365c290d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720cf5a0a738463dde09771760c86c3c526550c2664c2c5056d2d83a91e6a775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9a0e3841593eb99afc0276ce2c0d7990bc105c30fae1da9857397cca5be55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da2eaf9a06009626253440c057b58d2f8abe1b8164c012b282f37bb90ae4e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `323f41e2a34d26375fd4038071e0069c9b7f5547aa0e03871ff9c2f2fbfe68a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4333588f8994ca69005aa2d15d85c464bb2103646a055f3dac7f0e9d74461cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902f86d975532455d3564dda6317c05e8c64e477c7d1c5250f3d9a188800ade1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec4c6043ac2af5106e1ef2f4673ac420680cf98118b85e48645946a633d5d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cfff8e13199cc48f4f991eb1267cb2a15874b07bcf3d90958da9a1a1db35fa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49c5abd2c3b248a27c5633b31e247a67de1febb7e2cc45f61fe99874976d00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab6b3a65e56224e1270ded9e6c28e739a5a0689c1f8fa71f70f330402d8e98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7584a0fefa46519f4e084cc873cc0959544603fe76cfe17989702fdf78388a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01c98e5ea2aff42a0f0de0333c8cb7a82150401ad34b490b8da671dcdb966627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `071139daf6d7cfe95528926bab150e0e1fce6975a4dffbaecfe6c13470d50189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7706e543096a5267aef8651cf38be99a21680c45a63bd0f13518e8c247dd7210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694e17fa5e9d37373d300d2158833ee007011b2bee2cb2a7fddf25c2b71eb3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2656a96cddcf968840dee29d26d8b211bd42d8bfd43af78dc73753909c560e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6053489dc747649bf1a87222bff06918709534235636990c9873ea0c128a582`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e96cf9b5b1da24468f7af732358cae60073d32424c969c00b30fb934397540ec`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad285ee2eb2093384b52cb2231a8492bcd9be3be73f2755892b6883715f1dc9b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32cb5a15c53e8bd07d3b27b6c1192d60fdb119a12784223511a684512a51d297`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bce6e5db170b50717b73246204d00419c7e2fe8226b2e960ab4ba5fbb5a8d28`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8a76e7a42ab77aa68de87a3f5ea2a562babf04f0c0ba86c5578c7618cb3a3b4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bce841a80b24cad165d14584e335c8e998971664665e6764279ec2c908d657a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4b38752ea9fd51abae150c652b33e69087325103d940268b0ae2ca8efa5c405`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab464ff1b981308a77b796b2295dc58aaed3a9bdafc089796b981215f62f6854`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc4ac2dfef2fb804773780100af63fce305943b8c379c147e9849376a3e147d9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74b66f6fbe108d73b943c2bc06586d2e7541e214444720b187f20681b0a914f6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46cb80c8a8d3da565a69eeeee570ebe4ba91b6df29ee481f18441e6548c7378a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `672c4ff7f8903c53483b02ed12084402be32242867ec9045c2c9e439e683fe57`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b74d3e41992e52271ff6a1fffa8212110d0bd3af2df4f9a0cf4fc8a1526c4085`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da0915b5909662146ce8d64f877128d82221631ebd5bcf5b0c7342d50462c416`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bad6c6821ea0b38c263c5574adcefbf2f81d45bfe668e04a9b152487e1f10b27`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1330b32eb1214ff9977bb1e83ac3fbea8005fcf3de8f1b5705e50e47c1b8e48f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd437cdfe9d04d9d165cb5ccd3594292cfd5eb798ae3234d6ab98e441f5eb0cd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86c0764608d408b0dcec622c3398387b95125f88da600ab1205c23bb3f61ee2b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c69268f1f7f75c4194145735b1fb26626329ae5adc1341fb037bccbbd4466a0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d781e1f3db2bf40d238491a12f5d902b0dbbe3d9d40e3824077c2923036d85ab`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90a7dfd7161186a07aa50e4cf3f4315f37ff2aed2998f81590d10a47028d3a6a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e586cec87f00aa3643411b9fc06eafbde634240c8c5505ca0c9fa78667f6d444`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b60a6aef6283b2266b5b0bc3559ca57ca2a2787a41cec824b04650f2d132ac5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5347a013b56db984282f9fa7e508be5e375826860bff443e55d7358173ca0061`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee7202ea8f4a4aad971338353a7f24d538e3d10e44768cc1946aa57a6d8f4c8c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90752eb37427e000b32e7d043409cc7a1da10e01e9ccca675dfbcc0568027823`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebd6676804ac6ec5a9a5006d01e6087d3ed4afd3021bec572f51f2d7f080b05b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1575e3b30eb2995e63f3baa521ad718e282bf7dd5ee40b9ff036488433a68c4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bab93a44f62647be393e677a9ab2692bb201099da2a2b4ab8f7099e0bf2cf8d`.

The pinned slice and string implementations share the final ASCII byte fast path, bounded backward scan, and exact end-position guard. The slice path calls DecodeRune at the selected position. The Lean theorem proves equivalence with the string model on the same bytes by using the first-rune equivalence. The forward scalar oracle checks the result of the entire reverse operation across the comparison domain. [Pinned slice decoder](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L279-L306)

The direct Go comparison on darwin/arm64 agreed with Lean and the oracle on 65,807 boundary cases, including nil and non-nil empty slices and all one- and two-byte slices, and 60,000 samples using seeds 17, 2718, and 65537. Run `go run difftest/unicode/utf8/decode-last-rune/check.go` after building the registered Lean executable.

The independent control checked ten literal fixtures against both Go entry points and checked that the slice bytes were preserved. Returning the first rune failed seven fixtures. Rejecting every slice with any invalid UTF-8 failed one, where an invalid prefix precedes a valid final rune. Run `go run coverage/packages/unicode/utf8/controls/DecodeLastRune/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
