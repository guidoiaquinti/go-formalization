# Independent review of `image/color.RGBToYCbCr`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish the rounding adjustment and saturating narrowing from floor and wrapping variants. An additional Go-only run matched integer arithmetic over all 16,777,216 byte triples. Omitting the Cb half-up rounding bias differed on 8,388,607 triples.

Evidence SHA-256: `e2e35f48e6c31ad2ab6ad09dcff62818abaa23883d1f0d654e392b5222abbf7e`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `6b75a0c7564428e1c29c6698349b10b2b7dbcf944ab3c8c6ec08dc846140109a`.


## Current independent review

The theorem rewrites the fixed-point coefficients as channel differences, with the original nearest rounding and chroma saturation. The boundary sweep varies each pair of channels with the remaining channel fixed to zero or 255. Flooring disagreed on five native fixtures, and letting chroma wrap disagreed on two.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 393,216 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/RGBToYCbCr.lean) · [Comparison](../../../../difftest/image/color/rgb-to-ycbcr/check.go) · [Reviewer control](controls/YCbCrConversions/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected dropping the luminance rounding bias.

[Model](../../../../lean/GoLean/Image/Color/RGBToYCbCr.lean) · [Comparison](../../../../difftest/image/color/rgb-to-ycbcr/check.go)

Previous evidence digest `fc6bc1f321dfb964302143abb742a50e14701d519dba61f5b724937b7633878d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `da6b812c918e9b488b2848daa2b1807e2f596263855772bca3f1af7d4b1591e4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7c9d0034efd275b72baa018f944f596f8c8659a628add21be39ab511bea4e03d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `61c2427ba55965f0bf7e337e73a73a7ddf8f3c7aca01155f0981858a62bf3d3f`.

## Independent review, 2026-11-28

Go's int32 coefficients and half-up bias fit for byte inputs. Lean retains the guarded chroma conversion and proves an equivalent green-relative expression with saturation. The check covers 393,216 boundary tuples and 60,000 samples. The controls reject flooring without the rounding adjustment (5 of 8) and wrapping instead of saturating (2 of 8).

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `437f3d8229043f7d7192e62206ce2d1365bc341ef621b45b654cb7d7ab1053cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100c4cba377a7ae57337e2df4330471e833781bf3e7be4838abf364090afe7b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238858982b39b17cdbf0c6333627056b0689b14aa938f59e1bdd18d4c560043b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48e206a7ba47711b15432a075df4aba2fc88585b0ee4b65060283c2c60aacc11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79e53fa30fe0541115df2e7590c109f3eeefbc1e37a53f9ddda3309963d41c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33c511728e597f75560a16acb74e4c08aef2005aec5e2153bd5479399645250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cbfbfe0faf1279c42ffc19b5a2797e097aead17f9954d218387fbede904d68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9954d97694ae7fbf6e07b5447dcf190f80a9a4cafa05bb6af5d99c72b83a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707c4d394c3e013444f8e5d2b91aa1d3466645baae88e70c9b599c51af6e7972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d03e52ce74f5a3c2373e3b79bb02fd9325a50e9c4a00ad54f583eb7a463d4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2531f9e30d7c46c474cbc0b23dba0856245376c8f94979b958472cedfc0c898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d10c52a9bd45fdaaa21fe5e49866094bc97d5cc7f39a6eb6ba4d8d4552c34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4ddddb9f690dc008eda651dd74fcd6555ba29e291df9e8891f89b53e24e4c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c6947c367b07dba341418c77c9f592d243905e9c5b83d0091947d8fae5e465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f369e19bbf2882ded929613098da949aa61b232627a6f8664948b98fb4a6f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b52e25f2154a0daee2d1350da74fedaec7dd20ee0778e9855bf5ffa279c0f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c798cc9364e550085d2b311eee37d48fb1a591b0a22e43ae8cfbeb081440a3ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06eb52f8f2019a755c77a3416fdc16da4bed27c06dbc5885bfde908338de8013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8372691edc0e15edd7e6bc1c821628b0e8585d7fa19fc64c3d0688f2d6da18b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef177be795ccc3497381eb89db6edf95b69ebd41c102890133cfd17fa1abb2de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3229494d03fe9a1160f64a2e2f5bc87c0d1665760eaee6fc962c4370b8daf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942ba2772d6238704fbb6495bb24bff3673b97cd90bd7e79af04be3024e4b900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3fd8fb32a893791a066cb4bc5b4a1cc6de1fc2793007e9412989d9fc330a071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c5fc3009dba9d9c6dbf75b4a684472615872f4141e1f5c63b0b4b10a350ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f940ff5c739507a0dea1f0bac3f6b0bb9ab3790c5968d4474902d6ab0079f831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d316dbb2a2c9c66f95039bf8d098ad7d988c7767788567f4702f99f27a372f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd86939fe274c5c6f54120c6aeb848b3cd1def8313c7e158b18d0874f90ae522`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b09e97e470e4a7407d02bd106715692450c79c8f5934a73c535607811bc540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd902a5c5a60a38e5e1cf8a00ec5b602d759c8d76ba348e984478f845b72a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3495179575514b092ceb3fea332b1eec110d814883121ccd87941e91a5266e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c292762cb5d6cbdc2889ac46362607aa4a5d80c93a10f825fc0f482636cd539f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1b94e66525190fb54dc06054f2f1dd31776ef3163e39ced5548708d3e17132d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1eeed8bc58a9e2bc665bf38bc926499b9d6cb1b3e71ea8ab504b7cd3aa0a40c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b977ffcb4517d53b7abe4d152628a8cea0c4bd5ffa359b9815d5407c909ef80b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf2ab87b0aad2a960dc446cd8365dce5cabd4e45f0b7633b131745179699a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd808eb4d7aa766ce37c4294ea5348cf7d841a9a16f22da3c15634f4f63bb191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb96d0412756154e68f0b456a584993ccf71a2ecea493477a875f9f45e4fdbbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6616b9989ccd4c5669df589cad28f368072f320c3589c923e510cb8419f85f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a618f3c3f3b7de94a6f07334612a881aa989feedc4d4ac1c7ca61c8c9959baf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221becdf664eb2b7d85387617ed86658c7d1144b77f2089044be288fd0176095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a19ac781c5ff3875280e53f5c6cf20d6e3a2f5d0cbe7d0b6e5e42595940140e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6111ffd9a30906df5db7b55a9dab9c3006f42bcdbea02a0eb2726f16656a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a1073632640a8edcd85721163ba1a31ff315621216145291152d0032176c493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46f7aa5fdc15fa2beb69a2121add1768e852ccdde334c36ed609948d1352946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05f8b7c422281ca330119dbf80c0cbbd8e3c44c3601c739f07b366ebc49fb39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f00491de2690ab3716b0a0150a02983ea52b5e6dc788fc56c0fbb73965224292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832008d4f8b6e1dbf76076ddd6930366795abed912fa365881ad51c88f7d30bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b2a5547aad782179b4260d9e65d46463bb19efd28683d5e145090c371bba92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `282483ece5aa995899921ff225fdf6e7ffd3f1776e17304a07b91418d23f4457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d306d75a4d4da32ca3c2987789f5e89fcc5ab54b5fb4821376812649040e9e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d496f1f1fde81020d818be338ab0a3e4152badb574a40e54046161e9718634b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d68e5e190a3840ca3b8919339c4744e4ef21f33dd47bc15cf94211fb1980acb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b40986a1d7fda5c77a75253cf89bb2f73fa58f8e348a8516eededab502d8a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e024ecb6feef74fc3bcaf2a610d8a4c60f5cf82f28115f1db67d10d056df0203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e476f5f8dd23d91016e2dd40b4194c79d9a2a8fbff9b1cd02b9d13c684f822f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9668c2d751679fc049189449d6d507783ca980751cecc40ec2fd90aced06f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a36d7731a834b17e408d50d1a5b1bc1bc92c56d5d0f4941cda44c58d12379a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70429fbdb5902cde38e1b91d3cd1bae72d0622f2df23c9381397bf05d59f2717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ffd352586052e2a3c766954a89d2c1d44ff1966dcdf23d8faa4fd43c8f269eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b64753a9b35c2f5f8039b6ae6d1c2633a44a1bf6af8e5d85750a2b9f121dff53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221808215f57516a70d6f544a9267146fc0fea052f52839b27b66c2072ef93ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `096fcf5a2c20cf8ef49817745b3f090fdac33c4ab5465d201e6dbcedeaa42ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa234299a80b799b4f502997ec2009018ea20661fec08fd0d7effff8892a84b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d5d182fe07a7e789b1401da5355b073b6d7093c3e484e7de452a9af5518fab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c059e92bfacb063d095161a4e8d8e1b3e9877d9a7e47545955d16719eb7262b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8dddd924593dc9465f6af146efc0f10f2c04a41299ee027a9ea36752d4dafb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `809f7ceaf156250fe4b4b2249024b4993bcbce288ed43423cb27cb56911fccbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86501f3869cc73831e8de25ecfb01786f312646f50a879a5d15e70d973b7d477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ecd192a90f7b32435675670cce554f55d43d3ddf8f66f22d9f0a2e317bb500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5b69172887d3aebaff6da89e1b052b675a6b208e8033c8ef749523f8108ec2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4696ab4481f8546133acb82c1f3245bfbf34d337bd27cbae9c5ea2f74f16e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec11f821a33ee8ea324e3ac3f7bd4d3b76cb216d7425e1974e756191b807435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a587827bee7204181b6a68971b34436a62158f4ab8508bdcb8ce264c9cb2805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d5442445d22fd94b4248312c32315324e98b04042d98e59f1034b89a981edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae131d535fb6dfecd8f9870c02a9f256ad8395263da901866a4b63ecc2acfb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e940408448edc66e28814ca446d24a98f9b741fd93e538ceb87aae4c5371a2b2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d2ec2be15ab638fd00e379a47aa7bf91a5991af7af3f9706c68dcfb70566af4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4bd848148e60825a620e801535555cdb25b80ac942034a116b20e29689206c4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c72393a0aadd41c0a9111cee1a5d0c7e764eea8fe0bfe065c338cd25d4b7b806`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdc49a2e82dddae4cca480341dc4747f5668c522bf6c0f23d57cc83e68e79156`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `960400fa0a9bf972c8a881dc2b55889e8baea6b7e9a6799a3cfc268b0774bd64`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00a0128ebd1b191c7c970d6e90e89a5dc00d4486479ee2b7c46c00bf438e49e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3914ca9d0c4359f4789c8ccdd567f9fcfc3848cc3c645314dc4bd53f8a8f32fb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e8c6fe847cd0e7317b50d09bece0d6a9bc3410c5839a5b174cc920bd4e3ec50`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e75cdbb82a688c60cedafd86ad225a2804f2db1110815c992dfd7c7fab4e968`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fee3be7bf66c23072d1f1f49ebdaa63437c747cc8920638b1f6fd2a43146166d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9e296df8744c3fc7062f3a23c063ea32cf0987cb6f14fb713f21129b895d997`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a158327c49042dbeeb849be4935b3e9fc34c9bb7e5caed61a4084364438fb4e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a97b9f3b37a47f5ff7b7f2e54e12bf5ab33e2374b80470fe64d658d1f311197`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2508cfe075e4f9ec91aec882e1a0e31fd80e6225024e43c2d4e33bd21a15687`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2169b4c3173515759c859c4eb2f5d18e64dd2c7399d7901e9c80a439befd612`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `843bb44da672678c6656776e84e549f34d0bc3c8da0782c63dee2aa6b51199c0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `302c8e10bfaa42fe939e591f4caadf18fe79ac18a2852e65427f170e7e36ce6e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1f38d3f04299f178f03eed9f840b0e19395b324683523297c097f88562a7fa6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c192d0885c06e11b257621b140b312a51aeaa08400b766b60795c2e2a8ab82e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7846a9e536f9031c8a7b0a2db1eb61bc9b7b6198348f04d1b833d8e5f7ec1b94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c101383660784df1016a4c113d6935815d538e2dce207b40914fcd0d4332d6e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d896d44471d4a1b2834290a8c88d282c39dbe096ab62fc24f150f8939934ac37`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `beb6810eadb1bbe2271c716eb0d64863429c48f5e4c16243efc5c14352a5a26d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecb23d224ee6b089abf07ff5fda1d0b5983b3e1208aaa49d7692e8d4a3f434df`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a160c1d050abb5629b8857bdd87df44a18995787246cbd30fce364793f138d5f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d39a4347e2f1a8531efa4a184773a942a278a8547738a200e51f8d6de4eca16`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa5f5baf01a75e79532d146cb7541390e6a896c9d4931aff468fddf7a0d2d3ca`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dcb2d220015d5887358d0d8f8d7af7f78fc2b8962b5412a27a4961b003637a3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `474383610db4b3b9ffea2d6a422f83bd69396c4dc6782d1d29a5c08d8482b8c8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbc9b199aa76c9da9937e7ede0f5e35c16d20d818207643c0db2ab4e3b2057b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c765700cf848ee374fd7cf4ba60b6bb22c80acab7632e7ef931f4a5be893b19a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97823ea2e9c1004dbe0d82b34a8e9e725b0f3146c2fff8f524f0230151d86845`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f2966b6b392aeb0e74d4396fd0e0aaf75a4cc15e416c76c28e42f23c8cf2265`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69a49eee3ce91d3964062c5c485a756813085a089cd9b4baed1823a5b8434d5d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0f7ec74dc97ac8361d436903b6661bcb5ee336290a8d719fae46088a4b56fa4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea4a519d6fe0a288680473cc74a2410455975893a538673cfa9fdce5fdff76f9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53d274f17f4f77d4c1df87c128e898ae0c3421dc3b2fca8c5b21bb33a90c531e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0394384b2f44b425c43d46e60ca9df3bcd271be4890abf4545d642137ecb2083`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f84d036ea0f1ac6fe32059df40557a513b85499431490e0426d97460d374b4b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c6f7dbfb5058229063a12cf748ad1ae05fd99f4137c565d2a626e5e62f20679`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd2be4d2ec7f542e914a6551f26bea7ae9d178873b7cf9700b477afe37f484f5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `586b3e5ae321028d265ee6ebde02e56375f461f8a628d6a14b071fa76981bb83`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4711897ca0ca417313410b296759032b130202aca64f119497e44e0730a4531e`.

The pinned arithmetic uses signed int32 weighted sums. Luminance adds 32768 before shifting sixteen bits. Chroma adds the same rounding term plus the encoding offset of 128, then checks the high unsigned byte and either shifts or selects a saturated result through signed complement and narrow conversion. The byte bounds keep intermediate products and sums inside int32. The Lean theorem covers every byte triple, deriving the green-relative expression by the luminance coefficients summing to 65536 and each set of chroma coefficients summing to zero. It proves the clamp and the half-up rounding of the fixed-point expressions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L7-L55)

Go 1.27.0 and Lean agreed on 393,216 boundary rows before deduplication, sweeping all pairs with any one channel fixed to 0 or 255, and 60,000 sampled triples using seeds 17, 2718, and 65537 on darwin/arm64. Run `go run difftest/image/color/rgb-to-ycbcr/check.go` after building the registered Lean driver.

The shared control passed eight fixtures. Removing the half-step rounding term failed five, including (0, 3, 0), whose luminance is 2. Replacing chroma saturation with uint8 narrowing failed two, including (255, 0, 0), whose Cr is 255. Run `go run coverage/packages/image/color/controls/YCbCrConversions/main.go`. [Reviewer control](controls/YCbCrConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `6c74fa6e3db23469b3f0a699ec255078101fef3b2c789025108d592eac0b5b49`.
