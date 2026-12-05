# Independent review of `image/color.YCbCrToRGB`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish the rounding adjustment and saturating narrowing from floor and wrapping variants.

Evidence SHA-256: `b289e80dcef1153a6ebe64265374fc018e06262222cac8f6e982546f7ab949ca`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `915eb255f0cea5960a8ce71d70efa192dbe35673b388cf1ec08bd49f50543a9b`.


## Current independent review

The theorem characterizes the high-byte guard and signed shift as bounded channels with a luminance-dependent rounding term. Substituting a constant rounding term disagreed on three native fixtures, and allowing the channels to wrap disagreed on four.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 65,879 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/YCbCrToRGB.lean) · [Comparison](../../../../difftest/image/color/ycbcr-to-rgb/check.go) · [Reviewer control](controls/YCbCrConversions/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected using Cb in the red calculation.

[Model](../../../../lean/GoLean/Image/Color/YCbCrToRGB.lean) · [Comparison](../../../../difftest/image/color/ycbcr-to-rgb/check.go)

Previous evidence digest `cf7575589965cbec80006c011c11a782d580937e8d4a9937d39ec684be950a4b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c400d077c7ea289e51d10bb5fbcc3ba0c0a51db16d6dc9a82b04dfcb6d4b357e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `04a2742309fb4d8be6ff09e942d54c24ada5a3afc56fa31fb19dab35acf85be8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0eb427f5331484312491e8efe595850b92e63c331dc0caea896f154937ea6e78`.

## Independent review, 2026-11-28

Go forms 0x10101 times luminance and combines signed, centered chroma before the guarded shift. Lean preserves the guard and signed shifts, with a proof of the byte clamp. The check covers 65,879 boundary tuples and 60,000 samples. The controls reject the wrong luminance constant (3 of 9) and wrapping (4 of 9).

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `0afe89fda172543d8078d95e0dc84c482ade8962aeed28008c258063c67eebc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9359202b81c1def84a5d4fb7301129e3db16f418faa60e6165e7c4415e76f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f03062e23fbb51a237460a22f8ef977ff74e1c468ca5cfe04f8095f879b6520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56ede6a7cd76e75368445b13382dfe5bf53004b02fee0533954696514c5844b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9059021d92bed0c7a7525a0fe52a5f54f9973d99ce6e3e4b73dba6a3eda10ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8844c6feb0a87919f4fddd1f4f42df567cbbf08f14146a3d81ad7e6165fd307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eaae1805cd19fd45eab694161f9c7d79c4be06983e891d2a2469472439f8162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6aef434f6f01c4222e0d8d60879c285426199dc7678e3ad1093835a6485a991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61ef11d5843ed15072860f6351454b32ace7a757f91f855c7d98ed1b1f2023c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8411e9e1d3c0f20ecda96bbc3e743f9508896b2617810a3dbeac2c89556034b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `530ff4f12a53e20f4835388715e00b719fd8a2170cb02995e913e2eb63b0493d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212957dd7f34d42aba70c5b152dbd182e7fc78c33df7b84995b73c541b06cb2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9302e7cf235380761293d5726ce67ffd89c0207826c706231e9d63a2b257e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec04fe1c96dabc23616485cb8610326e5c80544634adf134ad170d165086c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5964f410f04a183e9921dbf1bd139f7e791904ae2e7018744c7caab126d327e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27a53a21b5dd52c9677ab339537405a84e4b5b19fee59a0e3b45de16908417f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac78db0efdcbc1d80dc44468daa2d84a784ed5265ce23bfce475933102b1b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0fc00b3dff75c9981a9d5170f227ff38ae9543beea896c8854b2eeaf55c69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696b8dac6bb19345da273516981349d1ef8130acad22961054afeaddf638ab7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac45fb7837d5e1bfa1c29fdea0e5061eaa895d5bc6862b05b60260783870c0fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b79c7dfae93e1e6e4f7f7aaf52ef012ed17e3904c5fae4c6f66fd04ff6f4d26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e1d84d47ae934ee0b5e5c19b7507d2547b1f45bddc09d977d8a6b20fe3a8997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ec8feef3da8322681cabec8b7e901911a44eca175dde6c176cd657e1e5822a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496611f9f9e782b0338da0725c4145ba89d35a2d75cc159e8cf48cb0a3ce6f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc40ea56cb6bbf10428440562f3bba89cacc4c312fdec3ef10b9e92c283151fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceff11f0e72df51c2e1519199a04a12dc0c2398ca18dddb870aa036c2baf056d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8058c8ec54ec2b29d8acfa18b83ee4e49ad0d91d96059bcf5d636b187ccf6e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ffd619f7fac83f861a0697a59805cb8d44d0e37074f2affd755530b21074072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8755e643363b654b269af195dad97881126482773b114c1b582484f5fb7efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `873ec2cbd1ea3bedbbcbf69ae0575b73f79712b02dba1ee1df3cbc0bee3056b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c383018f5d0b34988a7e9d4dc4100f1c76fa564f97fa8023b87dba99c5be8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df5c990ab3037b42a397d7a582435c58c3249077c50c45a6311755226419a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c4cbdc88c98485595833b7bfbe4cf45128ac903053da1a844d7d59bee33228e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9adf89901db3117063ff7af3e29d4bf9263f56f4ac283c8d472e7c3d70eb662e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `373a282e9589d187126013d632df2756a138129ab211a1abb6e3342c14c67f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a3c3e820c4af57f2682414fb0fe05a983cbec27d3e49f3572932d247c812dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce2e6eb2838e2c670d972dfefa7c698d2b6b43837f3dc1551ba5a0836c3e431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7780f26a868c7ace39c0c0ef84d4861ba14d72313860b765a875163bb6e3cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e41f3967e9596975068510304481fa5101b9357ab9b0234b67241021b34eb30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc2db73cbd40e97f0e70fdbcbe43113495d906ce972c16fd639a64accaed48f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fcc869fe75031dc006dbfacf0eccb2423a09b9c4dcbc4fdb57b25a660887df8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada12db9318c4f55cecdc575e59015ff2424049f29d05609b27ada4ea082a440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e2e7a02fb1523ffc82d0838a8779561e66000fb0b5279161007072fd0e6236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4975ab4ec7ec1f9093f8c39495c31f948ec6f10b7b249cc8c6a448bdc1908c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd1eb59f61969607dd81f680f99eff0aae17ff64080058e2355d5b3acb24dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d069279b36d3579feb7a670212f2b69ae7cec4bb3b8049a43bfbd220e3472d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `911e11cae31d6e81c4ce89dab3bdaab51263e5795d52c7fc978790ad7de89ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f3b558a8a440dac98aa87b684d2b3e890fb0e14bae749cc5f89c6b49ad1405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd8e032af932507f0d38906163e27d34b030317ed65e6993afac3b3dd3abae8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a5bc2e35901e78162e162cb5d02561472af27f313df953894a0cd7d06a2e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad9edede1a3fd06ad4c37374d78a0fbedbae9ed40813d59983e2c0503f3f3a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a23050e085f0dc7f345dbf2e761ed92516bcec8b54eaa1f6df904457c31bee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f490b988da9bb359962617c6448be85498ec2c33a6b3b41d69df31de3b62513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c19cec3ce88e250860164b6011f4e27371d02d9735e1a132d921a91946d02f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b331d1392b6d0e33963bdb70b962c2986a9a65ff11dbe24dd238c937b3dcae5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27c5da4a182b989410beeae88cea7e3d49c0c800e326a3735482225570b6e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a999eb78adccb32fbf524e4340cf2664c7dae07d8a79f42894a644154a4d4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370a5c933e0b7b2204a5d84ca2b8bf0410d7a347b583834b93825cadf05006fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f4f341ec15c0fcc6e3d251ec486529def845fe24b920f019085f0936ce7be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4347968059c68e125d39bcbbac88f576d354d78d7b9c605b755900d624c606d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275c1ad26081979182dc73d8f149916bad1c381fdb46234123a6fc1bf93508f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde53e6d448560cb31366f4b99fac53eae5a93bfba1b57b243c329d1222bd0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc6114677ca495ccaeae16f1aa5ec575015bbd14d7a7898060060cafdbabf9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c4611dd51a3fcfe25b2b3a82c4fe6495e0f5e9e840c593edbf939486026153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1ee53a7f789dd3fb067f93034b56abbba24f5f88e8f448019ddabbe7e303578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `197bd5ed49a58f6f811203a1bd3fc7a84dac754115aef53deb65b7566be3e7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b9ab3a6587a7319178304d03005b8b43c3fba3164b9f7f20d1afa26dc163588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baed376f2f944fa1a3e92f5b5c7369fc79a641c603b93fc7706737b9cc92f4e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef5ea648920a66955a5a90f0866a15a26d913badc1b22adae3267931501be2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7003ea14fa133bbbae12b17e1ecf5f420c7d2abdc3005c70dac3258a3e37ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67db315566e01288bfe872076543c9ddfde135c5ca71a1fcb311961a6331f0a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81707ae508cacbe68cf7889baef9f595a93206d72fb2166592fec75d3edc4dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ace6d944bf4fa5330d059f73b612a56c09972323ce77c948c2677105934b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4735ebc562334be38a55ac65eaa4347bad814d9ca5e44ce6203bb31fe7ebb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5904b0044db41c786c71882e84ff2f563598d273db64f306ce427bc483a8e9b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd8a94f12b8cb6dc551bbe7a110328e84d0010ebcfd9c4d21255fd9fde0f566`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `727537645fa1a8993e9c537b76c82ae2004e3a863d063049ff3217584e15ad08`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b057dd5f0f3afd0af11f279de201efb959656aff67da9b0ba991d6a4b2934d96`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e28fa313a106ffd13cda4697372fb7183524824d6d4dc38d9b96ceb7e8572a71`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a4067a1c8432ef72f0425f2ad3744f88f21b626d3b1df94838d476625bc4d0f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a70400edb6b3c05c6eeaf7c956eff8f1b5fd532bb32c3f4db3d2e3d3dfb1ad7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `497731de67f036c37b833abcf87034537e736e7d03bdaa7778b0ed33c63bcf71`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba2f23abd74e99619a50ef0d823901330a9ae7863a918a8200e0107659940531`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72ee631b00a07dbd598fb1063c8f1b1b1b99ccb4f327722d9a902dcc5a833b2f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc8836cb16079b4f66894189356a9eb17b104793a1e45c411ce0ea6d9ef7a796`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef30a62ecf22dd43f095de37709070fc70381aabed3b6caf2b8c1f1777574d4a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b22b95ce47294bdd9ffc060933e9f4333360ff9aa3e3931fddd395e2ee11c18c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d92f84a0c33d7dfe2247857ad208ff07a1b7d4ed4dd4db47cb11105da83f4cd6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9186be6a0c20d01eb4d553aa27fb70fd242f1673bf4257995f884023e3c9e5f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b9bf868de111bdd2d020c7d213bb1d7375c67c7e9ac5b3d47bad250aa771d6b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1ee7325814ad79c0d18eb6e6cb507d2053fdf9f9ceff7d2fb38e80d36d298ba`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40887cd487aef7deb83221ca003128b503f959d2fdf3fb2fba7e9a071db5144e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e3321d7f52a9adeeec95bc2c69816cae3dab0e19b15e5f5bbaad5e619edaf67`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b7854fa928c69978229c727ca0f1ad0669c1f308fabd43221c87e09e31f2dab`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05d5c0d2b89e3b1815324f6960c1e129e9546a9621f3841041afef84a146f16b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72c0bfd61d79b5a0b02a0acb82f9a19abf8118486b2d2898640b6d3474cfd7d4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1045153ae185fb1ba4ef9c88330df9818602faffc2c48fd76633380fe6e4c1a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3982142d7f49c17bee01dc4e04e00fc212fd11915138d458738f31719d7179e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1502e82b93b21a5681aebd415054e0ad378848e5382e834123b0825568c30deb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3aaf5114c7bac490eaad795188b08db520c547f8480331812d272eedb8ab2d0a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6449adbad7bc0b7d3e319569128ad62bad52438969e2ff90496e50623dc63e9f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cac242bafc1a3684a2435e2adb640ce057c4ffe5a093ad175a20a55343154bad`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a44747c89896ce03abff46bfcb4514f1e1ab85bf468a029d513d77804df8f1c6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1aca3e2875cd9e9609f8a0dfec9fe76b39363eb53d468f0d10d38a74f0195978`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0f7396b6aba8bfa0c439fe042370fb2c5a3918ac81c72caceea93846986bc81`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e44e83ee3cc8d778af315cb41671a8dbf7b75192321539bc3efdfff2c010d0d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1d54bd823833710522e9f0cce31e47fb3485c1de7d930eb3f8b15cb6c9f7af3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09631eac684661e1e4206185f02e305befce345bc129fc64a065f5d15fa17d86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcc535e796b26b17d4887c01e49a9f1c9acba99c4c83cd17d56833f08bf86857`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68c456cd928986fadc20bfdcaee59077343912288a661cc83fecb06afd98d66c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b45d0913812ce5c60154f30a4c2da3a1ce34b38db1ca9b1893d817fd53ecd021`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ac6a78bcf0b2394832cecaff6449d7b153c282790e92c558cf9616140bed8b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd8088bafc9fe33091ec82c1f40251e6863447dcd93e65586e1b376e57550317`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4929604318a8678d3826a060495c62f9499fd1655821ebd8e6aea0ab1e16b14f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f79a1f422f023325c91e606adf137fda3c7f2521af3fcbbee8390fdc8e7e58ce`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8610df3b148b2d892e4276e83d0abd861abbaf0d01d63a81dc20937cf2c688ed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a78bab3a8bcef8d442c0ac27d515587d3f463480301cef9ba37e6231f7edda9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `184c069d52a26ad6acc9962e41ade995272e406063ce3795f87df8d0eca825ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd2e9b2317ddf00b13675f08ca1003848aabc5019929c935de761c06085e72a1`.

The pinned source centers both chroma bytes at 128 and constructs the shared luminance term as 65793 times Y. The arithmetic shift by sixteen implements floor division for the signed fixed-point result. The high-byte guard, signed complement, and byte conversion produce the lower and upper saturations. The Lean theorem proves the resulting clamp for all byte triples within the int32 intermediate bounds and factors the luminance term into Y and its 257 × Y rounding adjustment. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L58-L153)

Go 1.27.0 and Lean agreed on 65,879 boundary rows before deduplication, 343 Cartesian edge triples plus all 65,536 chroma pairs at Y = 128, and 60,000 sampled triples using seeds 17, 2718, and 65537 on darwin/arm64. The oracle uses floor division and explicit clamping. Run `go run difftest/image/color/ycbcr-to-rgb/check.go` after building the registered Lean driver.

The shared control passed nine fixtures. Substituting the constant 32768 for the luminance-dependent adjustment failed three. For (10, 129, 127), the correct output is (8, 10, 11) and the constant adjustment yields (9, 10, 12). Replacing saturation with unsigned narrowing failed four, including (128, 0, 255), whose red and blue saturate in opposite directions. Run `go run coverage/packages/image/color/controls/YCbCrConversions/main.go`. [Reviewer control](controls/YCbCrConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `828396ec80b0c9d9e58e9816d8b5ed847ee56836e9bc2ff8318956e8292fe029`.
