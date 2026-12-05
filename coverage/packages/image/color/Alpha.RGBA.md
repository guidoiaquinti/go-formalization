# Independent review of `image/color.Alpha.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The exhaustive scalar comparison and control cover replication across all four channels at the registered width. Returning alpha alone disagreed on every nonzero input.

Evidence SHA-256: `2319c15cf86713344e75ba22f9fef6208f616ac29a049543e02263c32010d963`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `d3843ab0804b2ef59160f01d3a048cb5b9cd09c3b0c0114cfbb64c1dba5a1b7e`.


## Current independent review

The source widens and repeats the alpha byte, then returns that value in all channels. The exhaustive theorem establishes multiplication by 257 for all four outputs. The oracle, Go, and compiled Lean agreed on all 256 alpha values. Returning a nonzero component only for alpha failed 255 of 256 control cases.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. [Model](../../../../lean/GoLean/Image/Color/Alpha.lean) · [Comparison](../../../../difftest/image/color/alpha-rgba/check.go) · [Reviewer control](controls/AlphaRGBA/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected dropping byte replication.

[Model](../../../../lean/GoLean/Image/Color/Alpha.lean) · [Comparison](../../../../difftest/image/color/alpha-rgba/check.go)

Previous evidence SHA-256: `c96c75dd2de1831c5ff70b279bfbc5a08049e2dd720269767a655938dc46c9b3`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `955226b9f8bcd4f0695bd5935688c7a0fc21274f03ff6eefdb5ce53117cd956f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `496b1a17be88c4efe57bf71a4daeacd0670f2df082c5fd98c882e34839bec450`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a3d2fa9920b47374194664fc450e413263e7b615e8392029e2a7319af22c9318`.

## Independent review, 2026-11-28

Go zero-extends the byte and ORs it with its shift by eight. Lean mirrors the disjoint lanes and proves the four outputs equal 257 times the input. The exhaustive oracle checks all 256 values. An alpha-only implementation failed 255 control cases.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations.

The preceding evidence digest was `9cddd18f2765da6ac72c575aca24b27c87a81d1a9d7c0295dff0ead9039daa36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6824619fa24d6fc66012bc7b93ed3b073b25ad1038fc3f11f9b18e62b8ff843a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1342424e74231193f2d2c1e924526cff7b466ccba2ace0bdbcfaacbc90e6aa30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b3ee89492a502e075fc3288aa131e6370e343fc44a92a26859cd365b744920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cacc3c871f88821001b652b3e5662bfff2c96dd9302b87b5a520ff2b9293c4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `853890d22561dfe198104c32e60fe798878f305b4aadd1efb5f89241c3f18b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185e72ffd3c470edb988ccca532f3006f269f37da804d8279988c3efd38969c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc4423ddb631c2e0664467ae15c96c3e5784d4143b1323746eb265c8e0c3d6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0c6180430b2663295ea20492b496472d43f3662fc6795a953ad96ce26b5cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276d7de2eadda135df697873202b35ec24ea7e8b42a4a4c266ce32300bd1f1f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59502fbdbbde09b09c4f4b337d0332324c212d87383777d6806f6450d6a28b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abafe61dd6e0782a9372f01a656f65bb87d0560e4144a66e812d39468e772f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3115fabb0c97da641263c035a59ad210c68363341ee2b3d73fa0d5295a89478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f6d28549bc601c482a14e52db9f4e660c836eecab641116487efe60cc7afcff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51dad57a23a02ccd76f5a034a6d77d5b62e57b1b15b78eed0a8582f5d3dfe2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696e23f2e8160c35e07983caeb12efc6886ae1ee354f4a95cb7d6576f34fccdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9895187c0d4df161071acb16373f8ade65ea7fcccd6ae146843a8f434a57c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045f225b3ace1012acd1fa88e958a122123fc4a8d1c6dd62c5e2f6b2a9e15970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316732346aa5d82b8d7098b18a473d9c0440dcf0d2f161a22525cc244e808168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d03ce455146eb8ce425c5a8b54c9f79657f6ddddf24fb33068cec144e345c8c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5cc5ca4fe7f25953c719be9a7fb2dd9bad1760f56df2303cf2e1cadb68570a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e3d1a50791dfad9ca2dcccfbc1af45fbac1f84917d5f806db5c10b37cc8b933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec5a89baf6094c45feb6fb450bbdb46fbf816a76c9612218b5b3f04a60c91ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e58e95c8fe5d9e6616c5b1e16667d6e21e4f66e2abbd96ccfa0036481e84c0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d81a13789e983e97233e3797fe4168d31f195c9d2a071718cea2dcae9ddc669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6abdf0f51a056a04b060c234c329d9c4d3395c5e099edf74dc964e8f620576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721fc9cf6011910f3233897abf7998ff9f31a5d006e286497c44e4aa16d28e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31e0d85f21369b509b501ea1f16958acd441d14d6e2651bf3d9b87b94d2b3986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c44b9f7d02731df0d6511f6602024ab7ca3de82f56521699f637555ec95d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07da9a4858bc8ee0e50c650fc0dbe8901d0fca4b48bb7894bbb9fa8a8d57c6cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d60ae389581f560fb91468a46a7ea2a2d36f6a09fc378e4f54ffd6de978b5910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd91421ebd1265cec44cc4f150a8d51fb6114676a60eb2ce32874563b6df305f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b6646332f37b5f2d2f658412712c5bb1a325f43ff3480ec3950d270527ad309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbe8dae618a86544ab8c934c3ded51a69f5ae790b8ab8c203e0983741202bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27ca330026f424ea536df8f686d7eeb32a8b1f5febdf9bb442d1d407b5b49279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed518289c9974e2427f47ed6c120899cdcde854bbbdfbb4af2a91db30c75a8a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1446e3f01c0f9411280d770848d2241af1ebaefa53e8088a15b4f0b96c92b6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7d74c3989346354e9c3fe609cdf9bfddbec44b6e15ff2d43faca56854aca8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312b8be19126be8cf0aab1d2585d8014182daee93c3d09b5cb75f8923c818508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cde23bf987231b330098d8654dcdd536529aa91892dfb2e34f14b2101f4bc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f34aa62278d2312c075c8779f4d92a4ff9e2eec1ee237a3934dcee6e5c5400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd2d35aa6fb349e0bb845c17b6ff4567a3a2c7dcbe8ea052b7041aea6caa7202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e663818fd0ac947ebb676375a991a1186d4b310e092a0783c667a49cb056095f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3422ba94f5c2614bc2603832b59df9684a4765ba68c996457e864d6d4dab5c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59feaaad1cca2c5923bc6bdb1aecc1158c9d289e611bc7c47d532de8574409a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2867d015e28a5b73c8c1907612377f954d5f8d1893364398ab66c77e094ea9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e56510e969248a9fc73f90108a46ffd9fb79be3941da3dd43cbba4fbeae8aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57db2a1a6b4e04fa5e7412437ff4133f8118c14986a307c92a5b13a39d890d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16247de7d63ad4ead85a27627479d3a939e10f6e2ff642cf1ce0103efdf292fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f45eb65b0f1c5bb9d8700786e636921ea059f82bb6210faab79e2f60e9cfbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085227f1528e8f4dd5188ea59d892e2c806f79b149c2a5fcd150d040c763bc49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a6cc757f2c670526192de24382da5e639cf14c22fe479e2a81f1f71feb92a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `769d8595e4dac1ae927f41df1da5eb60adbcf4dfd43f2980e65db68cb1d8f731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9edcaafdf87c4faeb00245114b9b2a98f743459940af527cb0d4cc9db418f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346c2a42dc78c38e408c9a4bb77e319c9b1361ce0860bb766c2d1412ee53999c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f555f78b456e84eab186b7777816c134205e933d543dee961191a38b12adacb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce53f379ca0beb9418ece7538ebab3776ce93cb0a8ad376319afedd5263b11fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a73beefb3e6fb5456f2f22a196553cbd1639fa909260bb4709c1e60919ffe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0f7db7135a2b63d04ceb0d986584bce4ca81b6f893abf4f3bfdbc4a851525c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673b27e67e188a83b4c04e9ff8d3678a34063f8d5419517d469a78601a921822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90879c1e9594ae6eb51de3f85e2817e967702585ae6333edf23cffdbd9dad6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df797b2a2e906c3c4e85101111a98169049a54c3b576022ba308450e2aec1ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f357d05ad66fa5992083e0b0d701a16a4252016c023986a41f8ab163fcaeba83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e241ecd50ce112d36eaa38336fec60398bb1d073dde8c91c5e6651ad724d993f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b688e6624626ef8d870d6e3720c1139eb7f034414133d37c2ce7d88eb130d6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e92b22bb143d5be83217bff5c218957d242864c5c9b2c7efd279fecbdf3c521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8844887c764f158c6dd0fb43aa386eb9ce15d929588dc4d8c51634af0433eb70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c816aa97725cae1a5258e09f2284df2cf577eec9531105bbac118fe65919d163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd83c45e73605af26386ab36284bdb8349c7018f17752fc3821b4cd2f1f4d017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10f9f3f3639ba69efa35de691e343fed80277e3845f81c093a26509a23eaa04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43795849cc0fe051c392a354dece5d126944cb01121569dae155514a4d5ab24a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94881f1bf46351bd8be4ee8da0b129b184afffa6456208a90cf75e2fb025ee29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a03168d687d33a9508909478894e92d2efc5caa681062c21e0a9be67c86cb59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb2260f1dcc0e89b20b647f5f0680f106a7caea3276ebdc3aab22c4c3b1cc4a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf7e34cccdb0acbe42fffedcfb9ad44b82188b189a4c99de9eaa92a5f343e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b862a88cf100cf0f637c226f93ce9b2c51ea2c8c090711dbad1b5218c4232344`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92dea0ca3fbd5dd0cf5ad8e61dab9cd287f708e7ab1aa000a6cabf1b06e9d6e0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7d56b2a642125b4d6fdb7bdce7cae936710fd9d1356e13680bcaa98573b5c3e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a97df9d65ef64af0258d6d2303bad4ddb9daa5bbad05293202f0719907fcd245`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f9a04531a1116ef8edc87c9d3f09faf14b9e8b8ff13e3da42d6be2a2ac9542a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc72b097e4c2356f423fb24c83549d60a2ea77f2b4d891355581c5f190de011b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b40be9bd8af69a4b2551042ee3bda9efe0b30adcc75a144f7e2055589c3068c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `735b6d833f5d0046ee2b1d88d9b3167dca0dc71cd8d52bb1e87fefac3f0751de`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b66066e6a4b38523c8e74a89e8920ef10a2eb256894b82c2085573869bd0998c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f05f23a52dbb53fe088e020f07f39ff93f6d20f25f89c2b8eea15a886161c76a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f74422f37012e97f708ba91c8b1af48e500ccc28731659eb849722f5f3d43a87`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80fbffafde9c78874b40c312f46aa5de5f70595c6e4096e77b5e11babf87ab0b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2885c06d5c8fac6f495756b8c688d2d3062c8c13f81e35a1effffc98064cfdf1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d27c2443a6654813d0537096ed72b8717baab3d327d42078ef77e88713d389ea`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1fa986156fd49d4e59f8c2aeb4ff9c19eee1aef6f805b74983a9911ff726289`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64eee4a200861fa6abe885ae12321aa7daa3c61752255cd6edf940eda4239e5f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f60c6088d32e23bd356f4099630095231548659342d2285a7e4568df10ce24a7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c53407bfce0bec025775bf77a08b71de897aab988a476ddb220eb116ee84f9fb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `472e4b2452c03064805e58f0001ceb97931c034ae394d14a25ca89b20689ba39`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81a7a0438ffc34df1b2648672c625b5adc523233512d805424cad782044effa9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a8f0a659c0050aaaf7665943bb8a0ac5b5f06990027ca0662e922f76647e982`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b69e302c7da565c9ec2797f77c41945e94bfff22368ee399349aac23dfe242f1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9be44d60e38ef89ea763bb4aaf7e2605b5f33d0d59c3083ecba6122da8a22967`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `493292dac2e4b8302c86049d666e17f5b1bac79566de2a0328e5864a94b680aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f14e144c2930e7a74b53066df5bdc965623671799918173d61e2d6d9afa94e5b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29dd268706e65d3262a289777f2d62214d1d177c0514b381bbeda45cbbb974b7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d28548a835c70961acfeda7d1a26b0ac19a5d69800f587c480ed47f95c2a6978`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72c62030392d18b888b30f8c18a639151548755e936f000dd0cbfb7b10a0fc36`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6445db7db3d66c1dba311b134ac79f49d913210da34611c4d5ff67bc78457d94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2bd97e0fceee27d09d7ca17d9e2b3f62e021dda968be72dc7eb7473a28156fa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `466eff9e7fa4c6d2725e6f522405b128b8acd4c327c92eca2fd982b1d389b74c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffefe3a2af6de338b53d5d933e529ff6cdf0326aef52672bd2e8d48b07d053bb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36486f0c256c1ea9d5e1dfe76e15bb169e3b47750f0f80a12eb4b0c6b4b8bbb0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66d24275bb018ad978a9ab90e824125eeac2d30add7cfc58acad1875b94a33bb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a50a0c79eba8af9611ca4f8fc88b003cc4e23f4f8219fc247b7c313ef0004d8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `feed533a6417a553390e005dd55763f0512a6708842f929752bd157aa7467076`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2a5c4d183885de53438cd9304883a18d7e46648236ae561cedb0623a46ec6cd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d43c0556d05357c7441f2bac193143bbb776ee0b2e26d32d66785af0239ef403`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60cefbca17af1b70d778a501065c2e91ac6a453dc85f7b496aecf59e49ddce3c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `461bd4870b9655241bd9ba9c8b3a8a9497cf0191276001809da27ff35b5fd554`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce73f76fda03eea5ac53da5580315111149130f75d0bc802bd9e8ad9390372d9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `becff39245674db2d2a6417844814639f56260b11daf4bedf29acb8f817b45b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `988e99e3c2ca80859fabb4d5903b106f266373973a9238c7326b7e869a287ef8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f80f39dfa14f24fe3d50cffe890438cde999e6e6dfca581cf3a77977ac9e3faf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2cd1136b66029393588d4915ea056b02d7a4db87bcdafd305fb65a0dc3bfbc9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78fd95a45d2b46dc85cdaf258d8d7e1850a98c523c20e5b94539701f89ed096c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18b03b5277e74c2dbce9523b2a1eba8a721f1fef560574a34abb28ae3b9bc7cd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24a1157ce56280f6c21668d34844565a6b7a5dcead3b6de472d0e3672a4bf5af`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80f6bdb17ed4bd13065da3fcd558b0b3c6ec0291e69517c43779e083334fd929`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be9c780d44f6e7017694354d87b23649b6d022c10bc55c824a31afeb4775d03a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93edd30b2f14c14e17f871ba1b70424c70e364f2e8c159fb57ded70023b0d0a5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94e27880b289ab1309a9985677de7a2848de48638b461130e93409102dca91a3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3aff946f8af7d965eca21ef06941988a2129943dccfb916dcce17b40eb90bdd5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bf16fbb89c48e8a67daf8b6e9181f7557b59631bd2b84ca2184750930e0f4f33`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66888c0ce2104f3e8b5887dcd4f2bd0e287e92914227c52ec285338269fc7e8f`.

I independently checked pinned source correspondence and replayed normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `bb38f3fec47b236db923277828377df6b8741f0a14097c8784c80ef2d34772b8`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `903ddc4f4f1bfbd1554d58231ff1f097b44e2b0aebc822ca08e1a9ab9106562d`.

I independently checked the pinned correspondence and reproduced the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `0aa0889501ddd69980e37e74605a364c93a2dddbce9135a692ca9e91809594c6`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6783ab4b6f89ecdbac6e4194e0b240f4a71c008a838b819dfb2245bb6054e2ba`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `b0722067a0860ccc71ad672957688ea2de3ee20d76aa40d3b30409fd4db95dea`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `ecc333158c626b8cac418697265b11c5541772fffa67eeef8ec290dbd029f331`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `398ad5196fe276ca34e3de4927e5114c5f3d4d36649fe37d439e628eab5f62fe`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `16305c9a8b16dfbdd485159d707a10297c980674f9695b39a8ccddefe0477c1f`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `d6316ea26cc90fb64d80593869a8ab387361532c0e07b2203e5bdb0c1e27c940`.

I rechecked the pinned correspondence and confirmed the normalized `image/color` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `e136d0441f2b4168ad9b0d7c4eeeac673cc5f0076be453517e68acd42599cbe8`.

I rechecked pinned source correspondence and independently reproduced the normalized `image/color` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `c6214e1acc7cf4702dc90e1abcaf6b064a46e224c590ac1891f36c7797f0cd24`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `image/color` run on Go 1.27.0, darwin/arm64. The previous digest was `dbc3b8278b9fe2de9ac70052a8772a2101f558b05caf740db17a328f3c26a679`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 256 inputs matched and the alpha-only mutant failed on 255. The preceding evidence digest was `a6d4364e1fc1c205fa05a2bfd608708662be33313c9544fa7c16f5d913db5396`.

I independently rechecked the pinned source and reran the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 256 inputs matched. The reviewer controls reproduced the expected results, including 255 alpha-only mutant failures. The preceding evidence digest was `722550f1c2600c3f55460a689e0248a4da68ddb56125f1cac836fc09eb2dc668`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `image/color` comparison and control on Go 1.27.0, darwin/arm64. The results were 256 inputs, zero Go failures, 255 alpha-only failures. The preceding evidence digest was `aa9cdb754ea6acb7f000e9129c6e662c5049cc897fa0558e070f04986c0ce54a`.

## Independent revalidation, 2026-11-26

After the next coverage batch, I rechecked the source correspondence and reran the normalized `image/color` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. All 256 inputs matched, and the alpha-only mutant failed on 255. The preceding digest was `0587073a88f778745389a3fdaac259fa983333ab5cacd80bfd10cf9c5fe259e9`.

The shared evidence fingerprint changed when coverage was extended. I checked the pinned source, theorem and comparison as a reviewer who did not author the model. `make diff TARGET=image/color` passed on Go 1.27.0, darwin/arm64. I rechecked the byte widening and shift/OR at the pinned source. The differential again passed all 256 inputs. The control reported zero real failures and 255 alpha-only mutant failures.

The preceding evidence digest was `60f8fae7282a875a5e0e321a47945b566eb7c07e6918f924afb7637f56cf290c`.

On 2026-11-26, a separate Codex agent that did not author the evidence checked the Lean definition against pinned Go. The model widens the byte to 32 bits, shifts a copy eight positions, and combines both copies with bitwise OR. The theorem checks that all four outputs equal the unsigned byte multiplied by 257. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L98-L107)

The Go driver calls the method directly and compares all four channels, along with the Lean output, to the theorem's conclusion for every input. The comparison and independent Go control passed all 256 inputs on Go 1.27.0, darwin/arm64. The control's alpha-only mutant returned zero RGB channels and preserved the expected alpha. It failed on 255 inputs. Input 1 expects (257, 257, 257, 257) and catches that mutant in all three RGB channels. [Reviewer program](controls/AlphaRGBA/main.go)

```sh
make proof
make diff TARGET=image/color
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/image/color/controls/AlphaRGBA/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `aafe46ecec74ba4e1a2e2fd4d1fa41bb0eb9d08ef3df6e21b6732180726271fe`.
