# Independent review of `image/color.RGBA.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish channel order, opacity and exact integer premultiplication from the relevant alternate behavior for this declaration.

Evidence SHA-256: `b57ebb2ca2eef77b5c43f1a4680cb6b3cd7bfc00dc2ac40ba53cca0a3fbf3ae5`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `781d1c35c5b72fa29c72cf248f8780be9029188576c738c948abe949bc1a93b8`.


## Current independent review

The four Go assignments widen and replicate the bytes independently. The kernel result applies the multiplication-by-257 identity in original channel order, including values exceeding alpha. The oracle matched all 1,296 boundary tuples and 60,000 sampled tuples, including premultiplied and unrestricted fields. Applying an extra premultiplication failed two of three control tuples.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. Sampled tuples used 20,000 cases each from seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Image/Color/RGBA.lean) · [Comparison](../../../../difftest/image/color/rgba-rgba/check.go) · [Reviewer control](controls/RGBAConversions/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected swapping red and green.

[Model](../../../../lean/GoLean/Image/Color/RGBA.lean) · [Comparison](../../../../difftest/image/color/rgba-rgba/check.go)

Previous evidence SHA-256: `be6f015359ee93cf37b4ecc7216ed812eac258ec80cc2ce6b8071f4c3618a47f`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8c137f1080bca0284540ec6f2a1849a85bfe114bc455dbbef117f8444b0c08db`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ebd782ed86acc0deed0e01a0776bf0701ee76faca433dc5587300dd514c893ee`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7ca65a7a25702ec7f25e42e7129c4aff17aad686484db4c4543265ba788e6dde`.

## Independent review, 2026-11-28

Go widens each component separately and repeats each byte in its original position. Lean's replicate helper proves each value times 257. The check compares 1,296 boundary tuples and 60,000 samples, including unrestricted field values. Rescaling a premultiplied channel failed two of three controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `56f378b2a793feb5cd25ca0f3eb86c3148a331c8e3b8311b6f431f4d5c0bb99c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b22b740f6273857b3987875e730ee4d8fc046dc7e88b9295334adc01d7b994e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5a2bfbcca4f9db5dbdd69c1df49b6adfeddedf0797f51077a5484ef24eb7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa473d59eed7dfc0147ced5e5c9079c1ff1bc15b19f756bd49739daffdeae4bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a018afe734740390a00e7d3ec1db11d297a918862b735ccbe20df6253ca7e2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f574f9f906c8169bce80a39b2efa0e02a5cafa7e75f692ab8f1757478eed916b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e2b310bd9ab01ef7adfb053be7620e50ef8b8a3762c6ac57f24b9a1a35fb4ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d73a8c8c2b3cac46b4d50850ae6d478894eecf5745303207894a8a7e15a0e00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8451a9eca2ca2aacb1e1f9426b694e3dd4827cef3edd05bbd0aadfc553a63077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83af1a394ec6dcc3dc2d9a0b32399bc1d3d6da9d235591857d24a22da92bb876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cb811c7600e6385101c4fc30aeb147c5306aaad0562b8581d5cdce7242b86f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb9e142a2f3b867f248f8dbac776aac2f4935c52571b6079969ed8a2c977dd77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a6f51ba4a259b454c412e646d4fd92221e8c36aeb7e5549f0dfdfb45fcc394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db4716c79b0dc378092b7d266e3758e4f681808dc4851150238814909277ec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f27bf187ba50d050b26db7664bcaa1558f50d3812502049a9b7e9808708776b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e58d685d07b893f825c4ab99243b43600932b85f5abb35f0094d012bfdb3da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c4fe592acf07471f36085756e06a924aabfa14e7171242cfc990990e08f028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c53d7f63e3487954f593ce3a819d75dfab7ff5cdceafc0842f53aae74e58b5f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c11182ce715b81458632c6f45eaadcd3f1415d817e9ebd429ff5933f7b1bf6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d238545138031fc0fc239b32b151616806efd0e6f43ca6987326cba0c5f85da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63654d4a6db4a2d6d131a66c1b634a44fe6bdd2f1d682002f79660aac125e719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf19f390ed9f178955a68a9a5e06ad06dab0791af60774008fa8e6d1eede1e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0621db31c0661b1e24e96313207fe6a0f006237d1e5bca7d10e5492ac9c98685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdcf9f42adf71c9498ab24ab8e5d30e757e95023ef6cb70e184ddf4a24898625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33226dec630be913c117a7a00415f3dc539a8277de706beb843fba108d929e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa78e3b9676d20234c7aed6a15ff60e1b383928743161d510c1139389a41926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c40fb363f531c42efbf32b6c5457c403313063ad3e002c570c352602701968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e1b564db3ed292348394f0e4197b10d3135974195e3a39d7539724d393e729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe89376ea822a357ddfa632674de44a8d5f0c932930186a946d4797d8ba51f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29d49add32c6d30bac9aa7ac9ad4058787429cbf372cc2e985950e0ef686108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a58e04f62b7175ba64eb9091b767b8f3d29f56555372c99f155d416d9d43c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e214c3ad7bd48b5749de83c2802a9d84f9644d1002fee85fd77a30d8466c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fabfec24ba51bf3f806b8ace3ce0dfbbd542dc254486234e8cac7b68853f951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9c05205c4abd632217c1a3cef3f4f6924eb0856c2be3ba6080711466acd0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44b46755391caf5caef69d5cb5250f1f7804574a35481d02ac73735844cf7dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a7f33564a29ee64ea1402d390dfcc82b5869996cc48ed8e7fda72bc12becebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e6bb99a1012b6bc2df030caa287a7982a2474560cd34579086a32cb00991b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a60ff2405c5b3c8cf405e5eab1a873fbab39893d47024515c5138b457374f694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85e0052e879475787c5d5d97d169afc1d80d4de6702d71fc1cc52109f5c0abf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0e62927301b117ac9d2cb66f81abd05f7c1f62b40698ed61a9e99091ae8933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc7d39a2cfcbb76c1176035f1a76a0c8213d6f0e94ebc03411ec979acf474d6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebf4340b5dd6af532cb3df9ea561b2df6dd90ea0c6cf6a413419755e983f742a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3628b55fe86d80ff7281bade3bfde21526657a8f284dd13303d3888057922d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e90709ce7d2adf2ee780310d220fdf996b37c7ddccf531fb4c596d0252e17d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f0c0d6bcc17b58635e5821e6176b5ad2f0576344c2dd2e83d4dbae8b088605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeb839d631a0c2ee84408ca28848f1a04aa46fe1cc55bff5eea4bef0f24fdcf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f2bd88c0a97d0ffd8998a476134511857299d86441b975f1aa65bdf843489e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72dd798350b3850c8f541fef52fd8f81c5455161a1ddd029174cf617acb513f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64eb3254795cff7fb39c06e137c4077e0048d1ee0ce345c1836b31602556ffe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f9eb747bb29521a66a7be86c08de7b48fad263c6409cb91962458b139fd49b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a74dcc40803f4a44d9cea09b55ff6899352f4a71d4e9f72b93355f79cbf00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `747b0fe1353c9236ba6399329b560bd06ff245749c59312da50268e0d01c20bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d549b0448aa604babe541581bbc3e82cf8d8301f537a32a89679672f2596c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88158839b7583c2b7a89d8b34008d5aaf0341393b4defb1100ae73cdab6250b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76626d4853438e70ffe1b91c95d4e1306d38b892d41ba270eb74ab6c6c53091b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed4aa1c2c45d7970542cc51db42e22611f279e8314dfc8259d331c51a2f6b164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557274ce06147284255528d1d9bf25c987dfbc8f4181bdff432621af01e03335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a728cbff799bb7cb10c95135eb44c6bd4c2a02e1f1bb79a2728ae2659b32cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5007fc0bc12bd683a6739634efb31fcfc0214a68e0be23450c00cb195e1542d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5fde77f244a1a2fe10e5bf3e9a9cce4d7a51619a8d0365083bcb4d066505ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf03821b3cdbb5b11a3579377910aec4828eb66ad15603bb33ee1cb03af3b045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039b7ffc1df7a0d9fc701bb0d54dd255ae25fbe004ce98bbbb1850fa8c13b622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c788b7c56752bb3978e5de5e82139bede6444a967bcc235b1b8e4838723d31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `795a11314ff240f74908b7478992944b6b7c1bc4a797c796f67a96affdc15d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8c43726b3b39bac11cd64cae6a4150273df053ac19b7fca87a8d456b31e47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f59d122ad93b2261bef520e00bd4b2c0e92a1ccc8b98876a94ec1441bc0d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b49021b96612721d171fafb0796e020d2216f3090d0f747504bb3435860be86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f88061c9973e904197325df2a81b0db042022309d59990e51f4097d843dbd77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `236b50dced53f264ed2e796abfdc7276255be0583d9870ef87cf6cf00307b93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f143c3266b0b8e3f8925dc7b5102271fc4df2a06720ab74c2b713282aa2ef90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401b159da417a9e9da66da60745208a0a65c50d8a8db0f651f5268a5af026787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6851a9cfd885f7861c7e25f209dcdbff9bee961e8b6d38eda21839884c3785c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3499fc6cf607f36f0f5a6e2ac150eedb8263b54e394d12147c6c64cf0f50afdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5b288a2f3d776cb0bc66156c7af80d6a566b1a6488b0bd5e075be34d1a6108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16e039f39da0b9c8473a65238c415d7ee1c11431d8dc614d3dd12c80753d52f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3c648f41fd02557b99013f8170a97c1386aedafb7ee051675ac0eec590a07b8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4673d522c48f3dbf6407f070aee4f13ad8847778e6e4f2cd857be75aaff59f98`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24288e5ac2dc6d39b9111fcb4e5f8ec20ca5e3f1a8c42673b83d42613fedaf31`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab0e8702e3ff4a4aa4f111c5f9d4cefecb4370854d37ebf4c481a4cfde8dd9d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd57170d357aa059fa63c01eda61ecb00bff6306c9342e552c9cda03c943032d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6345fac221d61602b48206dede22847b215d9d937d7aae8349913d2153a4dfd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8eba17c6a2b08ad820d1434c9c97f1fbfbad38d4c3e7d49dfc70124cb3665f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9035bb86506885709f82f598f6ca9ba68092bd6ceefe79daaa71c6341edc7b1e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97958b1b73d100dae2bd46e8784a1b0f5a6ff4b59b7edf32fa130c94a7d6d555`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd8f638ed62f23fbfd1b9bc086417b20a5ef8e34cf62c9dd7ceff11587c99be7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b7ed52a2bde85209d2e5375b6d1c72299fd33ba4a4f736c1af46de4a8973129`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52bfc0d468aacfc108915edb966c8573514331f008f3d22c2e9204573f94e378`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e5bfd896a2a641694b0831205a5dcfd0a9ffde9210895522dc93186da8aee74`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adf7f73211b9eea4833ad445bcb63ead720ca337d0fa20c49d0fdf4e719b10cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a2e94eee29cf719ab7192af63239365f14d745995d36a78ad88e42359fa2ed1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcae7a77186652afddf93e6ad9fedd2c61638e42c7b4b33180082f31f9d609bd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95e3d1cb6c0584a65a8cda7740c14c1bd56b2157f2cd0789d2baeb33f5ad2026`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b8d76bc06e1c647119b43131884a3a7473606b8e0da05f6279470d0ed508dd7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c5b40c76379ef8f4d288e02e6750332ca9ee72731c6b8946022875d5652e70a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99cac2f12fffbc9722062e733dbaca0aa082accf2743e641cc931f806d283c2b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c40b53d3263615bef75b7812910a504108316870f4e336622f4adbd1143f595`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c433d11e8827f5cc5daa36ad2a02f39b32bc126e59ae059ec5dcee45a887aa8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c0bae145df105631f3cd3cd742f5558fc67988f2401da710ebcd9e6c1eaefc9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66427874c5f4b13388dc817a75776b3e1c9f7185f1fc0436db0c48fcd173b84e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `347b7b72b4e0a28762b939d05447316d27aeeb1fb04b0f74a132b101ed97e684`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `176440406222324af7480ba3be91ed50c10e736d5b53d2425017fcc67e2092fa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27134c019efb1bcd0019ab956a62f3b1c65d9b8738d93372d48df09ececb3d42`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `958bf5ecfeb3126e9772f22615669b3e7849b538e36b5c4b23a1f0aefde14e98`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b763c2e1ff4869c2392bef994d5b0c1623a3d0a4cda12c99955064e289882db`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30bdc0602d3c8aa1bb05ec8219cf0f0ba6959704f16c4a9485a8ed5cc48f3982`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a03794f8723efa003d440397ac31d2c01575f9533a09aea7e61659a9a7f4b8b5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef1b44eaae4e2e403c7007c88cf46c0a561a28e80ce830bf7754701f8733c7fa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1aa754c821a2a9331bc0978eeb88b2cbe42468cd419e67bf58447676c3dfd7b8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a44999e5d9340b86e68e895d4c04f221c0639dbeadbf2e464a0d4b73dc60da5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a88c3143c17894a74a74d68d12e5dea2756ccf97e330877d6e1c38c856dddf1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `098225e5b7be99ec6e0ffbf44a537ace01cffc7bae34ad60a6d79bd47c4c16e3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cfc0802cb74885b9971ae5cede6ce6dbd9b138ea769b850b62e561df39cea3a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3704d3a54f3b2a009a8164b62299a2da9ccaff1a43225dee2f3fa87e364c719`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63e63e349e159a9d9b5f2ba8cef7ea7572be154ada3fe2b2f2adf38627526e7a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee4b855529e9a7c8d68d05550a455657024cee5683ed3f99b4bfec2517e9a1f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a26365f2e04a4ada873ba106fced8f37b98b0240c9a928c5f342d1704006e04`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddd9cb208374a1a6bcfdca1d6d902a2836a11e7ac17b585e5327c61611c7c8e3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e52614bd757efbfa8ff7fb7819f3433ec25bfb1f543977972a75207ed330bcd4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd16e6a134d3a343bcf6ad151ffe30e3a625118622d9b474b24d3de931bea010`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `743bc138c17087d2fd103b82038a066d287b0d5520c0d620c33b84f7e6943524`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27864cbc4f5a13238ee3b4b5d4131b0475bed93fbdc27f88e10ad39c83afe182`.

Go widens each of the four input bytes and ORs it with its own eight-bit left shift. The widened byte and shifted byte occupy disjoint bits, so the Lean theorem gives 257 times each input byte in the original red, green, blue, alpha order for every tuple. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L30-L40)

The registered comparison passed the Cartesian product of six boundary bytes, 1,296 tuples, and 60,000 four-byte samples with seeds 17, 2718, and 65537. The sampled data mix premultiplied values with unrestricted fields. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/rgba-rgba/check.go` from the repository root after building the registered Lean driver.

The control passed three fixtures. Premultiplying the RGB values again failed two. For example, the red input 2 with alpha 128 still returns red 0x0202. Run `go run coverage/packages/image/color/controls/RGBAConversions/main.go`. [Reviewer control](controls/RGBAConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c5aa24a098ad8b11cefce50cf4db375adf2b7a83775bd171870389faf3147ccc`.
