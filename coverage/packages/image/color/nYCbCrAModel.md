# Independent review of `image/color.nYCbCrAModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The returned fields and call count distinguish both typed fast paths and the uint32 unpremultiplication path. Widening the multiplication and dropping the zero-alpha RGB words both failed the control.

Evidence SHA-256: `498e612358c6e03fc5c77437baa41a945b3028ca3f7ebdf40b041ce84005dc5b`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `c7006476a2c8e790c3975dde3efc0a8cdd686280093f506bfcca620e9e2f3a8d`.


## Current independent review

The pinned type branches return an existing NYCbCrA value or copy a YCbCr value with full alpha. The numeric theorem fixes uint32 wrap before division, bypasses division for zero alpha, and extracts the second byte from each word used in the conversion. The panic equations distinguish a failed callback from a nil Color. The control rejected both widened arithmetic and discarding zero-alpha RGB.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 5,122 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered control passed in the same scoped run via `make diff TARGET=image/color PACKAGE=image/color SYMBOL=nYCbCrAModel`. [Model](../../../../lean/GoLean/Image/Color/NYCbCrAModel.lean) · [Comparison](../../../../difftest/image/color/nycbcra-model/check.go) · [Reviewer control](controls/NYCbCrAModel/main.go)

Previous evidence digest `e04cd8da4e34ddfe86e0bcb35a28c4f36026be5133a2b12a7a1c61223f0d0dd1`.


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked same-type preservation, full alpha for YCbCr, and byte narrowing after unpremultiplication.

[Model](../../../../lean/GoLean/Image/Color/NYCbCrAModel.lean) · [Comparison](../../../../difftest/image/color/nycbcra-model/check.go)

Previous evidence digest `3310d3353d79dc2a48de92ec1fd76904f7c10699c26e6f79cb6c39f803d54b5b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dbbe9130ae59aa258fb243956f5b8ee4377d6597002105597918709ea93abbca`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `12e8a836fccb5ae77d3b6b4e9780c09244ec5c141e6e046a5cccdf95c5cefa90`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `78501f4b12644f80172680cba92e47ee8fc3efed783febd8ca7af402a77cbdf0`.

## Independent review, 2026-11-28

Go preserves NYCbCrA and adds opaque alpha to a YCbCr input without RGBA calls. For other values it calls once, unpremultiplies using uint32 arithmetic for any nonzero alpha, then extracts RGB and alpha bytes. At zero alpha it still converts the unscaled RGB words. Lean reproduces these outcomes and correctly uses wrapping multiplication before division. The comparison uses 5,122 boundaries and 60,000 samples. The controls reject widening and discarding zero-alpha RGB.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `c197b21555dc4c2c06d6bd646221d299ca91a9151b53951941641880d453db3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b816030eed1120b23e776eb3793775666c15cba8508b6bbe9888384f40f230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `904efd29cce75af6778e0ea2c1019053b405a6740f5d82b9960356f806bfbc06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94c091969d3563d2562bcbd5cd0504db8a18a17ac95ebb84867d36cce126e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b53e162a6b5f2e0f5cb5f785dd43c228286df1a12a8eacba1888fff6c5927bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9e83f3c5ed799a73e3698f1162f591c80ec8b8caab3399f088283e149767b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa682752fa680f48adc209f2a909e7ea729b62da6efa884a5e36099ac0b93958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06236517faaac94e64e4aa1071f794d3c5825a4c0064bc916be4ef155ba865fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dabdfc140652990b37f5e04ad7e66790144b9132631a37fe9ad0e80557b6ebee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d526760103cdef7de542b594fde71007dd65b08a1e1a250fb3b2d1b7c582ddc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f4762d840c4d2197ec0f2ee01f7d30635fccb57621a5c3b5b964edd609e185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a1b3faa6433f30432df4c78fbcf5b62e84d32778775fb43597b6b8c55b5564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621003bde1f3735ec7a45542095c62bca1cb039d8d596c8bea353affb47c83cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2af4faacb6b5fddddc34bbbde5ca10a33b95771cdd6fa9ec17c2f292c19de02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0161d3f547bbc984eef1097c7a75d211f3cb89064d7d05cc53ffa8e3bb8913f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd35c223c8ec77ff425a51ec8da10ef58ee046517fb8e1e916e182905a1ad123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309f31db7701f0bb292f2e9a68f4c8f042706374c4c7f54e5558066c1ae42da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bc087a6b2a2629602906c35d7fcfd3216d90154ca37d9676a0e5252bf413e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac6993166483624291249d066edf53dd24cc90e5ba10a0e02d7c0a03b8297f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284f40d081fd005e796b5cf7216f4e8a4d67d1c97c3caf7482a04b4d4b4ff129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b434d0ad1ff928ef145110a5454217d536a569694ed3777f5e8ac1233ba89955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f51f28b8a474a47232422ff3361fb1af2238754a17be2ec137cfc37dc082382a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615df0f91c717a774b7b00b4f3360fde41aaaf22a64d2bca78d1207f06a7686a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ae285a423beb0deddf91f7517911dc594d94fccdec89a5a122c6724d3a2088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a7a192d500963810ea95ec6be90fc67b1031f7f4313126322ce3e923b31fa8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b6b68c4bd7ee5f92660dd6f3249bd7c97feffddfcb90502a2c8f71b172efd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ca1382c0232b897179eec1d7f2e65f5de4942a4d6b57016066f9f5480bd7d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `759ed59d52649a559c61e6418d3e915e0f06df8c1dea3a49b937c2411d4d205f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `febea5797a3fcec57e4fa6dea706c4b040417608e6525ebc6bbb620c055ea458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1fd1bd658cd4f9184280cd444940fd4cf1d15af6ae1a3bb4ae6e8211f8beeb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea50447dcb0385517a6301fd1a21fb5df9d31cad91602ea89383955c5496088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc1a5199fd9164a7e247319e506bfe001cb06d6d7466b4276d8b9aa37c5faa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ec6522092e68242524f0095b426e9d1e930d093b66954826e0434ba20d81b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c88fc354f2c91af1b1b5182bad06dd62da57570779c9ced9273381113ddb51ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f08d8c1f3d48657b194e48a340207f78179e747a7de679543c6e2df2b194cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25dfd40c0d39d4ede592589bd3a12c6f8888ea5cda1a0ed4a162978a1dd06c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `600f3773eee5ea80e420e3293b3a8891ed8b28c0c6370c1a647e13d6775a6b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f25bc3c3ed453088136d243d0d0d0158c724ed02ef346bf6742d4ff6bb901f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0abf101f923068d8c1175110c4fa1ada8351d0bec360269c786e85f952f474f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46084f88d6d1e461ecc870ada0be10c58c8e9bec292a202e63c76ca08e6f129a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad9a14b7f784fc26dbac06c6a722a9de43f500517ecc3cc73df3e1584998254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14536b3a070c088186ea4bf8a5f27b525a5e5eae6357d74a27f176f403a2d613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80d4f95c14011c1d3a5867d0f82c2607f498583163a5963fec3585c5f0d0948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4f45b4033e6838156e7e4a6b9ef37676c8fc2de3e7ddf9b852ed5efdbf55a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c399d920ba85bb368c4e4b47ea38e869de7f2fd6b69d466c15b85b7bec77af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5eed89ae8676e4211397fb4f3361c45d35d48b6c9f8758c93521b1698e1a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adaa32c15b5b69e6fce4aa534c396857efd2e3ed77ed75bd9fe863c9d2def3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171f2cd8c5b0422f5958548e871e44cf85a456368b08c3a0792befacc13e2c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eff5a44efa2252af31d502e3334d51f1693059c3afe00cd0cc973ac65794b17a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa88c6cec76cf9bc449a85805b7225cc955f7b20b7b3e3b004d62e3a97f4e9ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa5c9499100fcf765654e1f08f0b35ca63df439787b5f842e2112e08495fafd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c45cd9768e7ddcfad9a5657cf79ddf64f7392c209b37f4160f0a8e12afc2b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb12229ad572efe80b5c4f73e2d13af3f69de9e68fdda7f22d16ac7fba76275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90e54ebba1228324198e3e063391682e5b5afd5367d7bdd53287de706dc64dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2983dde76fbb1030aa4f7f74545dedf425c7079863e137dfb2df6d4c3668a686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c38307e4b593c49d4abb39360aadb9c3a96a094eb27d3bcfa16b9f75a9d68a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98b6dac144632158c467947e2a63404b151d9df421dbc568a068cca7e824daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31238f10fe53854fd63e6c370cfdce5a68a6816539aa9a53635c231bc007969a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `653578c794569a959fd4e2c281a81eba24a72e6e1f42d917d78dd9286d819f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a242cef99e7133469a3a0a6c33ed364846e4032a9ab7adcb79f2ba9819c9ede4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643c0a69d05e80c8fe61e51ef9bca458567d7d9d24190783c96b3ea42252eee8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b6d81089193c64f47e4a831de98ea5b4b0418ce724900a55bba41687d0ba59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a679723abc7ec0c45682b6b702c2b6e1f6658c31d69451fc6fd70a4040ef32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a9c1fbe8b688ef00e9d0692796397ab3602887c9685aa3569e553fda496fae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61370aee8024c37980c67d386f48b31ad5fead1315f9f198147a7a1ebb000f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdcc845940fada7f4c4e01d9279076bbffe4c19889a848432191e9afe19109d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9615c3ab4e2a35769e4202a971cdb954f1deeea44c1e981151405c3a53af5ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b00e6672b4b6e49fd47da8675deba036379b9ed27819fa51137d8802c0883c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff611de1e1f4e1a995a57d28a921a3db75f0a80db8bce75ce8d9fed9440f9da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `071d9757cf1468492b37de7da708085b0100edb6e217181b838afaf8ea960832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ff15326e802269091cbfc4a714c70cd6d0e4c8643138c88774ff0497636f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db07af801be7793c4bb0c658b506e3427ad7dc184bd162da595ac7c57fc5788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `841950b54d0cd8f85d30be81d247f789a4d493c7af9362f9b91e590ae6d558de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a5689d884b2fa5ca7c887a8255f07a60417d7c794c964fd46d83b745da2701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c254c8bb1634b03f510af07e26c1b88a210eebd03ab90a9569cfc2149d0145d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e28bac027653415baf30c5319d9bf0ccc0b43da5866984bd21e97e77bd414e5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1f0cded896079f36ee93127c4631353e38e8194fcfadb1ab1773eddbb6dd550`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `338aea7dbb25ade50ad5261d5c7a0c0a3ad64de2de88cb04273541ac67b29503`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a6c1ddcf827545023eb8993a0e89415f31642cf1f81fc6f32b378cc02c99611`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18330a598b16ca71cee0f5cad9fe0f42602adf887664b01b58f30fe781be7afc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5eeb9cf3c59de8364feb9edb8d31ee24e4855753349efa8075484c156cd482a8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27ab0b519bab7c7bac557ad85683b038c25f7fa7dc153d64feb79f59a25b3e11`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e20eff125658408e44e757953c15224e3ee872feba5d705ef8bd19e90f6cdb98`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ac9f8a92219c8a9b41372ba0c86f03786f666c085d4d646534e7bcc13c1baf4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2fc82c2959e4a95a51bad3088be5143bbe78c189b6b4a56514aa036ee1e635b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72c47a44e6d0b5a35fa568197b3387e7a19702dfb0852e60bc5c096572b204e6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3c3cbf6d526d54f7ef8b5a992576245563d8442995ca6ca67d7d0a2dd4cf7f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea2cffe257b7fefe88224719da9756c5fd796321000d3a8096dc7c334d694639`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `462e2809b182730784d14d7cc83355cc8661310ce43d163650ff18150f1f1a73`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2ca93a9d8d06a3fde7a711063c219c1e558f80e9a9f2587dd2c118feb8e1e57`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57511eac404fe4297618d614ef337153931fa6e0169d77769a41e8eb587d9cdf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8c57f0cd17967a84571ab209bcbd18b0307b3b1b46e1cd0fc9dc72b2fa9e3a3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `748ae3024226934c39ac549c6182edc937aa4bcdd7f397aa5d90f02d7f55c71e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff7a5e589020a84581ef4e88db687c155d753c3416ce05c042ed32526806ded3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99dabae4e8e4165033a376a4bf01e6bd79d004c989c764b5db126a3c0e818c03`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca168db0abe6487a17a10d41d21d6b99510032cf13f6b524c4334e8bbc2a0bc1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34902bc5cdf02466e193fe680d0aa678cac295ce4d931f582aac20caa06fa484`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c0562f412df85f3db8b20833bb9f92b653fe7335533a599c2454ab7f2037c32`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc1e0b3ddc3688eca0a97c354bf401d51e3a84b864a1065984cee5898c871a06`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39e96745967fc1ce5319286b7b6340ce035badd332264afd5c015ac2cdb9c35a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `427a7420aa51155bd07d8ae0039abf66c834eda823dbdef109b3e85bfeaf76c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `901908ff8260abf6c2a1ddb0863b67d7253553a1d23c7ffb249315ac3382834e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35b9ac835a7c9fa295a97dc71e2d1e99521664b09e7c956e7527a3d9a48b48da`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba935d7faa7b38a91776c5f8eef2ad117a18754d1b9222d553791105c2672364`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `530adab73670d4694ceaf046d1dddb627b14b186f9dc70dc2a5430facbd10adb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39f38530313cf753a57ce0eae4258e9b55ada52cbd201e708090d9348d7b167a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2cd79812943cc582db89efdbc7e3c38195b4f3c0ae9c9e2213639265b49b41a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fa4ae57f7decb4794d71c5f959c59d720514cc2324ae983229cdbfc27cb7a6f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7dc7cebe99c81848fac55d5d7808a0abbbd373b6c7c7a22fe0ec79df84b220ad`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c8e365dcccb4b8226fe3d4afac56103bbc6b92e539c7ace1ee569a69ec8929c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25055917fd8915b81853ed790cb790488763b27eab9bf1e7fe34e07094641c1e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96ef6f66df69211dfad31a35225635ca82a7ca5f000e7e21cf79c500658a42e0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce7a3d0ef911fdbe8a8e6df6c8cfc74b3c841bf2cea4cf31f4efccd10cee3048`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9a55f64b937ad591057cbc09948b4f8b93eda5e59f29704e9078a3ffb2e0a3e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af0898241d0b7dcf2bc4dbd8239b56199586863e440521f1f6fdea7a4c64317f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06700909b8a7dac9bc8fa245d01aef1ca50c32615de73392f52bfc14c9b2826b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c965870e49d91269ef084b5a068207c9b63c853b4e43a1f039959e39e095a70a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c21be141afc6133dfec557700139aee1d313b7e3acb0383d2386b8704ca67385`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc9745444a76fde171e4867d090552f62963852cdc9647d6ffa63a60228c75e1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ee07feb3b13b6256f3d22ac69b1167a3d5ae0f417cd75e2bf427bfed37e47b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c17fb25d8c4410758092df58e3256445226e9dfbc17047deea7d8b43844bcc18`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6412c0d08982d89908ed9b17dd03d2853f99c5399fc5074171b17614b4743f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69dcb164a3b2630c3893f5daf73909dfc78cb61b7c859f5b5b75a16917a328ec`.

The pinned helper returns an existing NYCbCrA unchanged and adds full opacity to a YCbCr value. Otherwise it calls RGBA once. Its nonzero-alpha branch wraps each 32-bit RGB product before dividing, and its zero-alpha branch leaves RGB untouched. Both branches pass the second-lowest RGB bytes to RGBToYCbCr and retain the second-lowest alpha byte. The Lean theorem specifies these operations explicitly. The Go overlay checks panic identity and the nil interface panic class. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L291-L313) · [Lean model](../../../../lean/GoLean/Image/Color/NYCbCrAModel.lean)

Go 1.27.0 and Lean agreed with the independent oracle on 5,122 boundary cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. [Go comparison](../../../../difftest/image/color/nycbcra-model/check.go)

The independent control calls the exported adapter bound to the same helper. It checks both concrete paths, conversion with a wrapping product, and conversion with zero alpha and nonzero RGB. Go passed all four fixtures. Widening the product changes the result for red 65,538 and alpha 300. Zeroing RGB at zero alpha changes red to black. Run `go run coverage/packages/image/color/controls/NYCbCrAModel/main.go`. [Reviewer control](controls/NYCbCrAModel/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
