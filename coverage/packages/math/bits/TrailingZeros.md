# Independent review of `math/bits.TrailingZeros`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the low-end zero run, including the full width at zero. The native control distinguishes the result from measuring the opposite end where applicable.

Evidence SHA-256: `e3eb481f41423dc23694df79b61bc419a3c40d43645ff62736b91354b76b1804`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/TrailingZeros.lean) · [Comparison](../../../../difftest/math/bits/trailingzeros/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `6714cd450e5ac0588d017b6dfb7847625b9ecab51c2a25bcc57a0bc8991b0a0f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4c04570150a6e42037f7761de7c65b882a0726df6e6596d5d41d05c30969d038`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9aee3c3e1850effe2af063ccf6566da3f9c8e62cdcc7072bd07608c44c92c497`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b728efe87a0694076f53e7555b598131dd1b13f20993f5792a576dfcb3537291`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `c8275d3b2e0dda30161a6ae423b08b4451d26079b5701c80fcfe16eb435523c4`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `9fb630e6132caa87e520a6fbefe72c97337e27b8eb61efea58034c93a9df91fa`.

## Independent review, 2026-11-28

The pinned Go wrapper dispatches by uint width. The driver requires a native 64-bit uint and calls the wrapper. Go selects TrailingZeros64 and Lean aliases its corresponding 64-bit model. The theorem states the zero result and specifies both the first set bit and that every lower position is clear. The driver scans independently with a position mask and returns the full width when the scan finds no set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with that oracle in both lowering modes on 258 boundary inputs and 60,000 seeded inputs, with 20,000 inputs each from seeds 17, 2718 and 65537 per mode. Go passed the control's zero test and all 64 single-bit words. The reversed scan failed every single-bit control case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `e03b2c56eb63a6e58313d0340dbda1d7df6c920b3338cce00209c872ddf5b1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7511d8d19b565052b31a4959089bf1cf46abd82312d5c60f9da0672644b92312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47575aa914545055092384def9e63b5e934248b6111e7198a7169cfb668f897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8e0a48a8b42c722f91ed261bdd4c2c76c3b7762673a4005acec02630bf2cf8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b3253476ca8f5de4e42a083394a79c516466e1b75a5e24a907194196bb7fe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `117d403a5379982477b3a9d78ffe2b861a3d8c56c294dbedcc3d3fec66e4a346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc17c583bc6a3c86c6f733e509623a50044248946875e61faeb59e732d7f6b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e009594fb2019f59770689063d5195f6915821678d3953c4cb5aa2def0dd44f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6188e60bf1a7fe2272287302506e6e9fdacb4007ce50236811fb57de0bfb2d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc51ca2db23bdc252bd9ffcbf4722c5c7487ba1797b293600ba48788bf127bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9f7f65aba60f2c091af18451c5a1fca1ad130ca1929618f5b78127493a8aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c329151d517d2d373fb1c4c98006846b6c1702f8105cbe748465212de63c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84479fa5b03666188282db276e7ecefe0db770a3c0034a0f243076ae8259d6c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9492e4e87017cb00af229b05810f0fe0e89343e4324f1dde21d75df635b68e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34775ae9255177e4bd36b88a41e0b6fec25bbe038c870cec15cf2b78ef4c58a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3166a129a0be80fbfdb0d3524da77aa07859720f39ad403f17198e17cc09efa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ee9afc4ce1a8ea9635c98dbdd5ba733ac7b0fe81c1060fb214333a0870bf5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1b792ea2d62ed768b1de4e8eea499073e49799db75a4c3f117df43e66f66c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff4d219592ac5c9f122323a32290a218fed128eb2fe2b91e1852777a02de2ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86c5478d2e762c897977c442f9ae4f968e8de0cb1fb8d90c2ef45518bc80630d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cade7d77cfc5c7384c8aae385aea4ee2c6d04c2fa213e1cc07129b6ef3bfd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f69ef1f99162f9434da38d155239e5955a1e9c99aff65b115801182bc0ff0d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b84da4ace23c9c49d470dca797720dcb8079aa51bc2b8d3acb32b0e46d7fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107ef198f2ac7d8202e93afb9136c2fcd73b9317793a2565cb6cbd6d01f18f60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616c17d077773ca7c660d79e519e9da0bd3a3f337ff363ad702576f435a141d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d511020bc50e199e916f86e28ae4589f6112effa980204065141306a0fbe26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ccbfbb9322b04ece35a5c2e6adb8b8fce82ea74fc7f051b1e10efdc36fb1958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deb7bad5d51f70ab24342fa1414f10e34073ebc6e130dd2e473d90c8c76efe7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7d0b54c017b84cf809e53dc075814b57d312153bae6a8dfc4cd41b174958eab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a167fc51aa59a375262245a359ff1ca86f9690c3517492e5fb65b0bf3928529`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `361937ced90cca0287ba3ecb5e21c41d9940bf6d076882ca716e0118dac7a718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc13cfdec93444c18f977c091381f1ae4dab2ccb611dd9b9e76d37a92f8dea69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `431cde1fbebbadcf57c9e76d0e3420a885db0f3a41cf76cb1d444bec59967ae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6ddba1f20ab6c5296c35191fb74ddbbbb0265e07cd75ac22719338d55efa45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8976e43c6decf25371db76a8e653077b970d1033a86a8f659ab9cdc9233bd24d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef39159ceaf034b98ab05031c6e39d3302d54b895f08ca787605fdeb32bf444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9442b6f39b86f20805d68df36085c627167e44dda673d6cdae09bf760e5ab1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32175f73ca0cd70c1f841230c8f80a353e08f0a902e60263afd07dee7fd5c00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643f4d87923c837e15138606b0c8fdd32eb211cd7811c71a786de6ba20df8c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb3c28748cabbaa0be716e00cfda6aa0a74292899ad932849b09d7f931db696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092bec77308d2b6f080f9b43e698c1b0456df9f769e31de3a08a53756f252702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a572c96a3bfe934c02d756259bb1321bce1697bbd4ceb41ac1be44715308836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3bc2e41a3b2e8e1dfdc3c3cbeb822b40da772ac04a899d906432e1720ac73dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8789c4e01f8bd590c4ab4e6f80151be5e09a071e2fa75ad343b5b892b3ebe2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76996d7011791f1c5f49f987090a76c4c72ffc2a81a469b45a333cf9cafde1b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36a4f52f9efdcabb74f91c57e91c0d2c58c3ba976b4932898cd48f150c8ac3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480a2ac8f638be6bf71d47bfc7ffa2ba4c26c26167915fd6c9ed54f758e782f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c62566e197c7ca6694851af12917acb8b58d555c74febd30ce07a97e10f3e358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08eee4ad26b4e473eafc8178bc3570e2dcdd3e6aa7942f4122e72548a271a508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4488cb47432c5f46ac5769b187660ca26b3205b1e4968124c0268e29abd9e11f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760ceeb29dc2fe031e9f102a8fe70d1210a0b5da9fd66fc7f02ec0f84afdef97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fbdbad9005edea51fc1ae4cb06eab85daf22ad937c32b873cfd9cdf231fe732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156b1db7f6dd935516ecbe4bb33e93acd7bb838e5b9d10ef714caf0c5c40972a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72220809f06177f7f795d4b754657a4976e1e804843a7cd68ee0b4064567cbd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f49720e83761b054e329f9e9b9edcf1ed08f8a78d6e0f3dd6e1472e2ed24d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4860d49796a59402ccc5a8683d9cba12bd68a125a69d592327ac23639b5bfca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `264f1cf19422fcbfccdce69f600629d74dac061b9c5f0e0f0d179ac6a5c64e08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf246d6708a3ea2bed930c05867d4308bf7a55d1806418c400ca35b886a3db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1562dd533e8ae22017c2cec22dd9a0e04bb4706e27bfabb52b8010b8f136a8fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a14637fc800f9870b2e43a6242391cf0f6da9b7a12353cedf67a6a24545e13c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2333a7b85bdbcc6cd916a7c539708281d68e5f58f850ac5c6986ebe9394edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ba2f78dab88b45f853f41b4fa93a3f124f77d9476949929b446d9ac5f8751f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171d84aba7fef82b26b59a773ca36dc58724135312482c088584d43dbb457b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb840e32735a170a78a15250ed484409a619c6e1f412f238f4fc673c902a0939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b688f0df112bf2232933e946bff5af1ba07cba8b1e4762818aa6137643f63380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f310c31bebfd083cc5e921b5d911cd3666d469ef8a88324d310a4561be7438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850bd8030dcba766ddf10efb5b8c207b0fcff77130deeb74c4f254406d6fc9eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d17d0df2606fc1f5f6076f8505cd3264f45d4b16456473e46179fc80ed94c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f26424f9b4ba645b7174ffaccc6ca39e719e5e6d39d8ed44207b5b0c8508ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0315c75ceff9a2cca54185cff39c310c25e9b2367853ff0a888579ef6cba16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67911aa4d997dee49b2bdd54c4d055fdc0708498ff3664b9407884fa8be6ab36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e8c7b87263f991d7984287614960ea5c03f655c109c5def90ff2aebed06b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30253b8128043df2147bf848249d45720fff47ed29755d3bb05258543f3cf0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63db98f2b6d4d3571833d952bf838c5c90d37290cca74f17f4e5b3fc6cb338b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b75ab9e953be4e5e81c73402013578b8657beea5a82b21ad2899033f7b05a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26f1700f76dc849a3ad3e29d86e80ca943cc39e33c9c8e55e6a59320d70e2d07`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32c022c719ea5c932445331b13b263a4ae7025706638af53725f4033c0bd6512`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `148d53edbb8477bce7adc9a780ecb611caccf86ded40e0acd5a735e77451d8e7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0a0b21deecc57af0edd706df926ed567fba7e58d7d5a66ee3b40abe459e4907`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88a82e6047ba62ab7b0c8d9080dd51a227250adb3f182d93b7f6efc1c82510f5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9c8a47ad5cefd0a056e9859f339a743e024aa409b2ae9d138cb2324f6e0fa18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a085798a624d18b1218af6946651ff92dc61130396ed42d96d2f5b5238607a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f479d4b86d30cf75d8445985abb4d019081c9007718e112a8f597e3b869d93a7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4494d6670f92430a7504da4f45401d651c549727e4cd29a60ca6b99501e577ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b071ba1d016ae3c3244f91b702e6f9f7eaa0fb9e6199244212dce10301f8848`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51834956bea4c338a9393027ee521b66d09f663beff9329bd4f7b5d05738f3a3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64a2fdc29d9b41062513ddd6ce71a297c53022228100a3599327fa198f1fd906`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dcd59808414b4e9532739ac80fca086acb82a186567ef39fc9c8dea4c2acea6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e3172d54efb032bc4fdc5b1b7da08254a32b19b41cd8a12586390c706151fa3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `997a5eb94419028877d6ff2379284be3b1c66ad1e1ddefe69095c58d5ab0f4db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad82882cda9cf6263c31b13860252701d1536d7325015610a1f6925f9a96ea14`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8789ffd500363b3bb1c20063906d0f7e2dae97a5d59e51d1611f24dd16f257bf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c56f720281c9f9cda5dff42202ffbb0f100ee4925ec9e7f518644f97a6ebf9a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd059899398bb031e2b943a576a526b13f0a01f0d298d29b166ccba3183a062c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `093208d6db0303cd22e21262a72321440fa6cf3b371f846469fd52365822ba87`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca8f2c1b94b7542504ad71e6736531308245747c59f2b36787f329c69aa81e58`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d3a8e6f1889963c2f0528aab4f2847800ae51026baca85b1e810058abce5918`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `193e2e5deb6212b49ffdce7ee68353966b0ad924485c2e681b8be09804d33beb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `279f88823c255e16a9d539f3acac7f277552c86f950313d4b3c5a6b21248c1a8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e387ad3e665f3000d53ab54b7c0a00e5cc925a78e131c4b086c4e2af1fd53428`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `effc32de5769b0d72cf7e01c660fc675a615b0fede8af33acef1eb5dad72ede6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59ebb4c0dafb37d4e2a9859aa41108d286c12c1c90e54962daf4802e9aeba55b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cd216b80f33ff855e9b4b612191946a0675578df38c17f402e9ea44dbccfa8a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c78bd78d27f185b6072952cbd7d8545addc8b7b9a9f762c4e56ef63c811469d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c73a5d9737beb64bd5a0c1139af3b486618df465e03eb76040a3b5a7f39b02f8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcb8c3b8298e78f4797516bd47735a2b9ae8afcad6a02e6892c89c9cb6424c31`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf276d61433002c478e9046aecf49881590edacb72a857d3bc8354fc8f0d3256`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb580ce37d61d98fd2dcb44dedb5cc83f899b376e9948b22fd36ad2c165f57cd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `965f4ce3575580314c549b07505dc3dd9326b8650b80c0139acb06f310f81b5b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b50ea74a0473b95d00a8390a0c5b98f51398c71cc6517ce3cdbb62bb5da6f592`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9e5b257ec70b0aa8b8ab7a4523d824e0948865fe6134d8a469678458bb38e591`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dbcd646712983e61a182787f7027e0b4756982ed21a52c5d85a101dd0b60f88b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8049faf8511aee2a193629490b991c445905d2b50577c4469339a2c2558c543b`.

I checked Go 1.27.0's zero guard and de Bruijn lookup in `src/math/bits/bits.go`. The native uint width here is 64 bits, so the source wrapper delegates to the 64-bit helper. Native uint32 is outside the registered scope. The Lean model preserves wrapping negation and multiplication. Its kernel proof isolates the first set bit and checks the decoder for every possible one-bit input. For an arbitrary nonzero word the theorem identifies the least set bit and proves that all lower bits are clear. Zero returns 64.

I ran `go run difftest/math/bits/trailingzeros/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the low-bit scan on 258 boundaries plus 20,000 generated words per seed 17, 2718, and 65537. The arm64 default profile permits compiler intrinsics, and the disabled profile exercises the source implementation.

I ran the shared `go run coverage/packages/math/bits/controls/TrailingZeros/main.go` in both profiles. This entry point passed zero and all 64 one-bit inputs. A mutant counting from the high end disagrees on all 64 one-bit inputs.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
