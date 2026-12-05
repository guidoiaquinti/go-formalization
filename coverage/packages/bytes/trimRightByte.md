# Independent review of `bytes.trimRightByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/TrimRightByte.lean) · [Comparison](../../../difftest/bytes/trim-right-byte/check.go)

Evidence SHA-256: `5a2b5de95b77ba9474cccbdc5c09a49b5692265934233d1e08759039f7f291f6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `83de9875646346267f49b3ffa7fe9db350c14555f02f8b9beb1ff270bf3a511f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0eabd54cd5c751229cf51842ad59c0c1b2d346f46dc29fb85e3be73a03390e7f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `480901a383f59205646971a05a0d62307aa41c05bd35d0110eab5444fa4e6a5c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5429d5219f7079df40e24f9f2cda37574673f65bb7db3fb8771e7ecf2735fb76`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3552e60849221d1a3661c3a11079da9315b07ee279defeb5c0c9192eccc9fe8d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01bf0044c5f350a2457fd39c0324c1b978fb00152d2fb4bbaec4399b0b7fa36f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `59e4fa7a496196671629005ae10cac6a9085a98bcdf7c02d1a9fe82b81b48104`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `913cc488be00a701558037f33e5bfe6ba5b90ccb43995fd21e18bce5c7fd71c3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `21704306e40c24ea6343887c5c7c708b1b6f144782828db5a4d27ebd95b0b5aa`.

I independently replayed 66,304 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The isolated model and check match the integrated files, and the registered control passed its distinguishing fixtures. Previous digest `91375d3c07684052aed189ee71ef884ad7265c2c4e9e340717d5f40f8d9737cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `059ebe4bfd2588a5ee7ea6f645738f64207ee110ea8afcd610f3e053f93c67cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568df96692e146ef8b94470916efe4e4884c69fad5b7ead1eae0dac4a25bd0b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61259490bec9adb661bbdefc0023d03cbe4b6c62c72bf409b29e080c287db83c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `133f1d39c26242b2a41ab1c710e146abe2048031dcad8db4a05ca1107fe3b212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bef3d4f2fbc09dd65de5f4d7ca693b735dfdbafb17803b11558655d12f6b707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1df774953e5b040ff2528c0db15f3712dd8304e9b1b6b37565bd4cae131618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2804db68e1f89fd7bbcad37477ad78142e214e87e7769ebe286a168005e19112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e978e9aaeb5bfab70adc7340b4c51e5a0b3dc0aa6fbdc177906b5a81b0cae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df8603251e548faad3bd35d51073add42f69a1d0b0c7356485ab1ae82b02b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fbabe44c8cfbd1f3088b593bb38091f08027ff599ad4d3d599c62ca7e7273d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb7b1d35035c67704c937e99da2b511c99ca2625c383b7a86e308f79091a7a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dad971749ecedd2d35e4aae7dbf4f6d6865f4696002f4af7d0d981e76d8b15d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `655383f60767c5961b95e001f97bd4e5986c300e8b71ac226ab5de5f9cec1300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55f55f176fd3d10730ede846b4adec7566b95935165c32e8f1bdd41cbf5d5ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbb84a7599001ae70f2c98ea6a0c58f13b28c8706748d0b4d74979761105aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c48b7115531967e8f806814807294fb56766a7cb3ad8f69eb4ac6c1a8ec7cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb67f3a32caa6b3582a68964c1d5618ce7ec58cc3741a57219f5e6ff3b5f11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `894fb5be6b67974b5225e7aae6a762ae38775019e6c072e94f94eed0ce015b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c4d256b46bc66e5d5891ab16626e872aa0cb33df7156971f07765fa8d13045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69e0e9b92eb9fcea71cb6677f6a98463bbdb389cd93c0a5ed50d6a5defc859eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a066f39b884974d0b8ef57d0d60d573c025c4bc7da107d15a12d06d00ff61842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb88b620d896d1ce3953a18138c607e7175cce3f50390e424a0598396d8db649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f771f2dca81773a8caa38b9645a3011c067194a9f631a3ef4256445c22fe16c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff0d0e2dcf1dcfd0d1796ea685baffee28138b4294ff7672df50d43df738818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f0a329f2f12a0be6c6a6c4fcfa89bed96ed307cef208b231539437e68955195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d69dd6bf4f4447ceb94cd46b53b8c3c99de25f0d3abab213d738c8202e55be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12bd7833fef9387f54bc2e0324deee46cc459787986f22ad61c0e88acd1c323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff8bac75284fe110f3658b686f0a3ce7e877a17e51ccd305bd640f0ca9f01d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44f7d3fd9a9d783a4a9795a14bcafd91c9a02d14574c86e3ed92f94c65aed15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6aacaab81d73a26eb4de73b0514e8bda6867f57ad2d25bc9e85221ee3d842c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55397e5d282a82c6b90cc9f6fb2233938d7e9ed6b6024fddf3e1e6290a9c53c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d1f66efe518c7bcb9ef2ea7002377a32a0bd3cab06cde8625f3d86d6515fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53176cae1942c0843f2c1c1531f86bc3ede916956932b26075394ff89052737d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163d18a9899a716bcfb2bf30bc9c585e940e476362803e12926bb1202cc698c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073d21d53c63a5daa1dc3cdb7203c0c680ea6808bc6cd69d86ee9865c75e4d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b99f14af0506c9efb87b2ae637c6f4a356fc2b3f2f00c22862d06ec531031566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3885a2e36869193e9a4063f16b74b1faeb10fd99819d4195b0e7f15887ec7115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0e64dc7a777e19c426f67f4c62b0ea9d0d4acbc9b33bbb7150c69c387ad10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626d9c5a2cf546417b54e22501c1a6bcc11a3886e79c9229802fba76b41b62ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb540e4ead4f91d7bef3e07e2dbda85bbe46a0c9a6d4b9acf320c20a5faed09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf362602321d4e5179b5bc493aa4c7748be76980cda5277fc3d9df5033be15bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7efdbd8d95b12c93079394805ab66502e98e5d88cbb7816d8807b8ef9a106aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e540b0896a8b3b5ce86cf875da42e4a99d87e3946db81432bc6285798ccbb756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c5494a4585f7d25d12d9aa87d7ee18960ed8e3954591a0553959e4704af547a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef3e0e61c9257bb2c75371a87155f0bc18476926399f674cf3dd630ffde0f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4d904927674014257574c9cc8c30ae213e09587915a60bbf3b8b78355f81b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93be8690ad24617dee849ce35de9e0c7abe3d8d2fc28617e4f827363a7caf026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6482d4741783956abb2d9c1c5ffb0829d90367d6d9fed28535c174b1e3eaea39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f8ef3851b3cf8c03564a538b647dbe51721f1867af6b697a5f35850569da85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e811975a380a2319da9070aa8065337765d514352aa0e41f62b89144d7acfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bafaf29f1fe0842642b504df33d8b0ec4655fc277b85e4e782a25b60b331b5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b75923bf30c652d6b478b15275ba2b80e74ba2d8ab5e711064eef4523923b155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9703cf738606fc5d82f2e9ac4a59080c72869e94fd697c07d310039c2f46c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd48633ef9fedd1127ae57420ded387d0b7f2269c10ddae122992e55943f534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343a806af54305f7bd1444eed06f84b331a64536c083642dfdd009539be323f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb7c9141c6d5d03c9c881bd01f9f3d0cd403ee9f50ab7ac9e111589281e4ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777ec91ca662f6f520294215cd016f08dab3fc76f50b4935ef8d9d967ed888b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f68b80a19cfba757fe4515588eb2920de82821dfb0f69601a596db385a60bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e95b409954d379a81843531b540de39a90389fa221d16931b3d502a2dac4d102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae93b7abc493d39a8b0783b090aca7dde08fbd217e19316273ba0f93dfef5638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91eb86423c9cabdf0fa0970ce943592a2b1c4fb243bd3afefc00e177496968c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c7e98b4d03c7fe8ce4fa57289bf41bf3b2ce043ccdcdab75bd9610a0208c36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc95e756bcdf90c58b92adfda35070ed0741c3abba857518f5d121c3eb404d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b342bef096460136fce3fb784082b54443b26d7cd0063fbd67ca215156b1791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f31aa7776914e87c752045eb09c23e704444fd79dc76b06a9ef8d4507346072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191100beb76cbe1c2a700ccf9321a02d8ad0cdbc15871535a0ba49bc70ad8a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e6d98a7e507d2c871871667a7e95dd9a73d5db9cf9f420929d05b77c2c961d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2eeb01451c0e978acecdfa0262ac0deda50d21abdfecae3de6ae97a1b06646`.

I checked Go 1.27.0's private helper through the same-package bridge. It drops matching bytes from the right edge until it reaches a different byte or an empty slice. It returns a prefix with the original nilness and capacity. The model's reverse traversal and registered theorems preserve the same stopping and slice behavior, including a fully removed nonnil input.

Pinned Go and Lean agree on 66,304 boundaries and 60,000 samples with seeds 17, 2718 and 65537. The boundary corpus spans all 256 cut bytes and every second byte, plus nil and empty slices for every cut byte. The independent suffix search checks exact prefix bytes and the preserved capacity and nilness. Backing-array identity and mutation through aliases are outside scope.

The independent same-package control passed ten fixed fixtures and detected four failures when dropping at most one match, eight when clamping capacity to length, and three when returning nil for an empty result. One fixture trims a UTF-8 continuation byte from a valid encoded rune and preserves its original lead byte, as expected for a raw-byte helper.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/bytes/trim-right-byte/review`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
