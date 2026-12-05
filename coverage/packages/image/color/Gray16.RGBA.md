# Independent review of `image/color.Gray16.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes native precision from byte narrowing and checks the order of saturation and alpha multiplication where applicable.

Evidence SHA-256: `709262251964da755c6bb86b95b57ba4b00cfc4bb02b1aa48e39c16333170913`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `e5eddc71dc3fe6065d3955a240b7dfd49fd692467af51efc5de12f9f0057db19`.


## Current independent review

The source widens one uint16 into three identical RGB channels and returns opaque alpha. The theorem preserves the full unsigned value and the 65535 alpha constant. Both Go and the compiled model matched the oracle on all 65,536 gray values. Truncating to the low byte failed 65,280 of 65,536 control cases.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. [Model](../../../../lean/GoLean/Image/Color/Gray16.lean) · [Comparison](../../../../difftest/image/color/gray16-rgba/check.go) · [Reviewer control](controls/WideRGBA/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected replacing full opacity with zero.

[Model](../../../../lean/GoLean/Image/Color/Gray16.lean) · [Comparison](../../../../difftest/image/color/gray16-rgba/check.go)

Previous evidence SHA-256: `4afd3560e0a3bf13a7ac684bbf8402aec3bbccb8c3a85b81b295cf588b8f01bd`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4c5670e6f1e094f45a326a5cb758f8180fb0ed35bd019ed56588e77ecf9a8d95`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `07ea895478213a7a279a6f475d94b8ccac90ebd7888cd105831bb26132d3e92d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ef9318185b0da0ed74fa940f031f95d032a7d47ad223b004cbb73515addcce82`.

## Independent review, 2026-11-28

Go widens one 16-bit luminance into three RGB words and supplies opaque alpha. Lean proves all four exact results. All 65,536 inputs matched and narrowing luminance to eight bits before widening failed 65,280 controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations.

The preceding evidence digest was `c6de7eb9b0a83b0ac9498a733b747a24b4afc01cd1d569cbf5a465b1bd72fc1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbf1f62e6f3574da37f256ca21cb90c32c9fc6ba175bc980bd2292441fc43eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b655b4b5cee7103d0b03c61213c50ea78104b2a3251a1a5446cacb9023454712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5739052543a32facb6307b2a88bca1ea96183c136f9ac15598ba4ad9e3062b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e6e1ddc3192d41e0dd29a6c069532b7244898f38aff94149adea0a344eae21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ab4ae68e22d202c28681cb711acf20f185e0fe1312bee47cd35f50960648d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0fe1351335602cea13769e5a560253db575fcd6a797a5898f56a287b387a3cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3bb3bba4a5d8651c379f9a86e57ed3fdc558f774de59b9e95f701a87188a042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d551be68104c07a4405b6b26f2835a1edf89ed7b8862f6ab0abd73e06ec26731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78140872b3698debed20862e207fb9ed6dc508d398a1dc433628cdce97026de8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910453179a5d766022efd84c491d9c98ecce2c3296de4528275844575602846b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e867100d960914fe5f958591f0ca6e75001e759cb713e8a8ab58bbcfd44d8730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddd04f12f225014c0f64ad9c551d122acdfcc111ae10ada466760c00623bf8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657c35966c07908790b4d95e43dfa492b7b39376d96b40b1b217bb71beb09fab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d914b11ddb629f56eaf3159806f82e8904a8a4d8faa0b5e2fb4c6da569512689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bccecb835b75672d5cd09bbb21335c6de5ae75b82f19c452788af89115582c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c534dc7397bb5b9fe8298341664ba7f6fdd104c94796b8ce5c2e3f82ef76d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb4cee0f15eaab02a00ebce815501239d0a4c1c165f5c3f2a75db2e9e119473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9531656359569e5b783539f6043c84b77f5955f9278983078a52da557b389a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3db3cbc5fb85a017ce84f5414fbbd4ad089bf9a3fad5340ee04b36691a75938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `274c129313a53b368a791a89d5c897eb1bffda4827882a9243542948e40b7964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891038521259930a6c91f29c23098d39e7e7fb615ced6314bb3d3af8599ab3a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b1569972ae48dbac12273ac8cf6c47f58d49598ffd4bea1cff395baf25dfc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a49d2e7ba314f94c96121940c8a88563e094b3017ac7b24ba80e3259240ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a0510c34851e228200ac86074ba8578adf69be031cb05d1705d425bd9dbb0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f321de94aaac17b6603e7dd2b560d11538f0de5eb74d5b436f204aab79a625c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5da962c0a94178a7d8d66d04d759b366109cc0a02ad8e1814ed37ed70b06e303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c8802f1597502ccab09bc83a7407f5b05fb3de5f2118a5bd444df2bc96942e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4290b7321c30112c1d6729a675dabb86916cc47a354b3baf065d6f553f186a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dabe7eae1ca2755f38b5523bfaf06f74715a3b210920ced5bbc1ce3998604115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265107c4de99a7e592dadfa12ebbd173121873dfb5a98eda60c06aeec3bacbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6178b78e169714e17771ec86580dc398cad17eb2ebb591eaa881a1b4fc10fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb5fcac95c89a05b4962583c9ec6d54a47ab56f54fac4e2cb00e5d151fda44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5cc247c39666995790bc7ca9ed6057390ad895e97b3f734cf6a87b0e9b25abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c714df1f19ac27572f4f3cb946256cfa8b882fb57c763b33e5e5472719db8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3e49c1f91fc1b4e6188987c46a6e320fb2dac6b53a63fbff425660991e3244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4118560b46f33d13d79852356cf25ad5d6fa84c8aaa352b6b6ac38bc3f91d628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ed3e11c572ba6fdde064bb9647f36b987f20ea4b81aa57ecae1420c10f7595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e167ffe63a1397dc37ab2c741e197c86714d243c456d83a801ee7aae65de2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3cb5281dbf97119ddd36271e35685a8d243841b8fef559078bc15b138335125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20576f8a9908a3582b62bfe67652f1e88e89a22207a97ad3d530482c92fa2abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869907de8805ab9f0e76fdb229d1ddcf0a8bf0e7665e4c51f0cf5679f1fc01d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46483b5850552d08b0caf50af203b034fa6b07a8741533a405b3f88bfa286b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca9ef67425a81326c71e08146eacf139ba200f143909b4a6df56406ce8b425ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64845357bc061a615c4caaa777c7b381ca21cc4203d39d5d423072b6a9ce0c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f61209400b2a5be424a637bfa789bc9d9a29f947d46d1172a40921e93fad34b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c38df6a4326952b2105cee4aac6e4b1a0d5f8d4259e151638c5810ae9fa9b93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247cbafe5857c838f2534cf397d37febf52a97cbeb90667cc5e2fd9a2015a89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239e0e193689dd8e5066b915a7ad0a01b1b510ebb497afc8e56fd2a7ff686a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c5b4cc106a5ea49c092978589657c5c096359ff7664ffe2758b812e802acb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc72c5a1ae0f71f199535e90d0ec18f5c2d0aa00fc63e6cfd9b3f752fb7a5ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1232b3c1829d86bdfb62449d9e4b22e03c21d6d4f34be8aad701f9ebbdaf23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `450f8991cc89a5cd527a4e84383ff64f65b81eca8a3bc17e5af0da0b45f70f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aab4bcb9eda347181d47d9eafc265c31f773aac2d15e360de1645b4bee6f2d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb21646c76333158c0ee438f75f744c17107a878e2cc6b822e9dfeb18151fd3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78702554929e311237e815096f06f3e4ce28363da827b8fef40bf9c434ab646e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2131b4825e66ca0a0faed79fae04f2dc2ff73b92608f21a6c16d01e170fe6435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b5f4396100a81c0e3163bd1070039cb7299dccd591e25b2f5fa90664d249989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a737a809751fe5413fa2d8b8d2a3bc14054ad8a4be7b73ad2d0e6bb855f0d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72dd36eecb3411a028798a60c8adab1173b4848403eec44cc17aaffa045c29ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df221884069ce4d3bbb3e0dbd7c70dddbd6853bf35555a2ed301f1a564df4424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0498d173042de2d692fd57b6f68238278f22289b0906f3871dfdacaf5d35d6c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f030fe429121e68166931b71933855b6cd0d30f6c6b4644bbc58d2d279ff1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c77c502ae9ca74491918bd60866026057a592c80b8dfd9a85cff51ff880a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `479d3ed9dc6655fdc9346ca0c7572cd4185467a078c783072b2448ddf3e0e34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb9bc7df58970682d32f0595e2371514fa7d61953354067ab6902cced7adae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557564212e065b6e9ccb3cadf6186df6226ab1a25fb663be904403d171defe2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3704125f7a323d01881fbf0b4cf734d49b604f363ca61961fb5be4dfe820b1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0e75ac60a66f1626043ee56f6b73490add4595e9f18c5f2a723d167c043525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4808835161ce633f6906a390f930d81c5118ce17623b0178153a722c2982c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96b8f8b6661e6e470e5410bc5095792e60bab89ae0251b08d8bb06092e218c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bfc5c78fd40ee09a4a5c3a25d0067d4deae0d0ca286a3101daeb40ed657834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be29fc1877ef15725e64f01c46a665930cdb4091a180bb427ce6f8266767ca52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb26485365346be9533045d3514518c887d597f3ee54472ace89862727e2ef10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d50f5b74cfd74fc207f87e15ec14598aa99340c1a49e2e3768c25c25af0fd66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fdbd38a512be6d1dfb38d0f09e5ac773459c976be3602444eee3a696b103355`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fd8dc53f09172b382c6c73ef4383b3141a391d68df7ff70cb0bd224f9010ae3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b1b83548f6bcb3011565f42b159040b1578fa702b49691a6ea8c5fe595b8637`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36395459f5d14541eada070dbeec4a9226d9f12d52df0cd065204da69b9eb600`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88845ce4651efb3b5651b168a39704d2c922585397d51fa3b2245d622140cd83`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95fd56c55bdd20e659a2709c78467964cde3a12f855c40791a43e9a1723dea1c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd81f5cab26ffc2c59eab0200a3fa1f6785858fb41d095b7ba7b9b031d507be5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `812c87b4719326f2e95a93f92e739e2aa05f42912ca8a3e2454e77a09fca4f5e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48c2bcc852e38785aba9b5d94d2c5e91face5c8ba092b6333ff9bab2c2cbec9f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d07f3919e904abdf90fa34a4ff1b1cce9fdc65593deaa4667897d7379b78893d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `299f0f35285daad4ef60c7b4442bfbeec69826128634e2af309590b25256d9f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf6168aa824cbfec24c253df604fb704c4a9cde418d1e93e036efcbd92e5df12`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a23abd6b3f86ff611509bc7568a117eb0761dada46dea9902fcfa846d7ff066a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9f9cfe50726972a1543e06c689731802fadd38050372b2dd540723f9e7e2bad`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43a47238cfb8d5d0613ca2af9777f9b32ec3efa3915a6223d4b27499d2a04b35`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f32ba440ede23e8774e503a2ee68a1035f247536b93e26e26b492280a3db1b82`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f04e5afdbecc4cb360e20c8f949dba52fc2bdb3a457119a3e904e62a89c409a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c9ff38f62165ae2eb9aa943ea549e57cd11b64fdc7dcee9c7eae6afc8ce6a31`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5326786a2975c309782f823e9cfe94084fe3063125aaf1b343284c529c777049`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d4a5df12e2caa90a4ca6f69eba1038fe954e1d74bdd502b9540476908f3255f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb57a2c1755ac5f64e4fcf9dc0affba62bdc1a6a2f7078453117995ce7e27630`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25545f162c771544bb750181c488e1d5407d0fbaa7d33a7b3de58ec427bc6b26`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `713567bbe7d869ccd4b7b7fb556b96baf6a6ec8aea3aeb948fd3179ae8517e2d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73feb3692db3090c42364bcbd59662d9d5c0c6ffee99566cd6a791c5684d3311`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `699bfcafbfe9a89533ddd5371bea49053a7c4b2a3d00489ab39201d79249e1ab`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d55c0ea83d01365ffeae438c4752afe93a23bae01f444fcf582f5fcc1d67922`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03ed693503dd0d5c7a4cfa84ba462270d2324d9fbd0e65ff8f536958a857c0b6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f063b5d9336fdad08028abe316ae923ddb3a8a721d38b4cc0400780600bd7010`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bc743c7bd1a43d60f7c2c2b8cda4e4c6233c056bd272053d6c431c963acc5b5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9fe29cb315639073e13b9c3a7a5cdb65b9c13d6f592fc38744b1ddffc77a9a0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29051448263a547868a3597936054a156e4bbddd4762bcdb10b11315fc9bc46d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa9d8b3d21fb5dffed687b4b623c1b02a2e63b49891227107cea88df8ed194c1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6dcadbc3f8b230ac2149a097903f15307492f00e8c87903d7e2654345af16a55`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83e5e9de09b6412859604cbd92c8b2208d059b6ec0d272174a4c53ef5e79df20`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ab755793d4ecbd4c96ed79e3826fc2a6731bfbc9b6c224d41df9cc9b27ef774`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `617b22421df042fd35027d36bee81ccd4e3c5cd6adf380b9d85036e56e817954`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8461479eca1fe763d337bacb7febf1c392d30f1be8d272b2338dd6af2c638066`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22c9cd32b05d51179d4d219db2d84a36700c35ae7878861a75cf9a0fdcff40dc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea336c79f9e3bd1b6f65eb4c03c1d62ad4e9a1047c580c1cd9f1c40e19fc7781`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `610fdda88ab5188f0d2b6534a1d962e71d63bdb831e89b60639eec6816b8d5c4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78a03020918d4fe24a9a97299d16cd690dbbb60d6d759c5179a32118c807f278`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8782577764126106cbca736567d925756251e88f908773af6af466985b7cde20`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `574bff7e7407b4f70c2ffd6a828aae6a81e7e7593951508b8f29956dee0d927a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae16c7b5024fa7e467df26048eb7584174b17a3c3ee7114242dc08ceb26bc362`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `107d96dfb49952653e70fc8d77809317d4504b7f37ac208d8f127b9af81ade6e`.

Go zero-extends the single uint16 grayscale field to uint32, returns it in all three RGB positions and sets alpha to 65535. The theorem proves the exact four-channel result for every 16-bit input. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L130-L138)

The registered comparison exhausts all 65,536 input values. Go and Lean agreed on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/gray16-rgba/check.go` after building the registered Lean driver.

The control also passed all 65,536 input values. Taking only the low byte failed 65,280 values, including 0x0100, which returns 256 in each RGB position. Run `go run coverage/packages/image/color/controls/WideRGBA/main.go`. [Reviewer control](controls/WideRGBA/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c10ae83b19bd9fcd723cff5bc34037222de3f8654b9d995cb93e4b6b804ae425`.
