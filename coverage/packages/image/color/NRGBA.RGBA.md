# Independent review of `image/color.NRGBA.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish channel order, opacity and exact integer premultiplication from the relevant alternate behavior for this declaration.

Evidence SHA-256: `c906762405ea0ab475e63d0a33f5dd4ee27654b484cb7862f9db68df7b5796d7`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `f2ec2028de343ec608c6606a5046f913778b521c73feb5d683fb5bc523628f1a`.


## Current independent review

The source replicates each byte before multiplying by the original alpha and dividing by 255. The maximal product fits in uint32, and the theorem decomposes each integer quotient into the channel-alpha product plus twice that product divided by 255. The independent arithmetic oracle matched each of 65,536 channel-alpha pairs in every RGB position, plus 60,000 sampled tuples. Dividing by 256 failed four of five control tuples.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. Sampled tuples used 20,000 cases each from seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Image/Color/NRGBA.lean) · [Comparison](../../../../difftest/image/color/nrgba-rgba/check.go) · [Reviewer control](controls/RGBAConversions/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected dropping alpha expansion.

[Model](../../../../lean/GoLean/Image/Color/NRGBA.lean) · [Comparison](../../../../difftest/image/color/nrgba-rgba/check.go)

Previous evidence SHA-256: `57d9a42240f4232483459a00766b11a64ec3dcbd46327ee7cb021caaf7999c21`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ddc4c222b7eb887c5e6bccc668528aaa8c758958b9ab5fc1ff99f80ffe75ddb8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3b0c30fcd7f65b6718ed15c1d7d27def923cffca133c01cdf1fec5a9b9af4157`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `02cc568b7a47365340081cb2ce4a41efc4b0a5dd0b01aa349e71967d464b1d70`.

## Independent review, 2026-11-28

Go widens each component by byte replication, multiplies by the original alpha byte and divides by 255. The product fits uint32 and Lean proves the equivalent quotient using 257 = 255 + 2. The comparison covers all 65,536 channel-alpha pairs at each position and 60,000 samples. Dividing by 256 failed four of five controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `24d896f4a9d3833454678cc4cc629f9f5b3448975bd5368dc83fff4ee1e0b7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d8dcdc4317004b8bcc0fc02e5231f3a90d805839911a5363a56edc2c38aebf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb52e4cf01617e0dd283603e658de28bb7bc333d79b274e80b6e9747f8fa5968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecdfef37f746d5fe2f054a3d984979d1956f805134101a0db049f7e1bcdba507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5939eee19b5a8f585947ef4936855726abd63357c8c8e70a604d478b708cac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755bc6d6f72ba2125996b01fd66388c325e1824d5a1c10bb7d20ebb9cbb464e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4629f588c573e25e62c7c751cffa09463a9e3eed455280623c8e54a8fc526d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525cc925297046865f395e18d08a56d33846cbe76de266a99203f6162392d663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8000dee8a93370d675d9bacb698415a10195948d5363cdabb36b7262600b6ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5683c6dd3f51b884871b7bff8083023bd6a6c17c0492e6fa25be23c1eaa2c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26345a63263ba9e8cc23b4e5d8d25e8529a01f43616f933d1c3a5bf213d29c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0efc9251fa5bcfd9c4e287efb15d3cbdbe83804dccca5276c4e7313129c8437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9362045c9985ff3f4603465ab223c6008a0858b6b67ebc07ece9184b668eaf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8ff4c813b389b5e28187f0d2415dfab5dc478c70abd59ffb69b2579fd24abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34097c1d03ef7ac3591a4b55faddf17c71a71182796d686461eb1e5e313a5fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526d9449e5dd7203ebaa8f64d374c01c7931261d918d187c1b5852e57c20bbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c568be4e705c9d790374dccb3409b6344ec2f6fb9c788a5a9988bfd2254f746e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff61d8805dea08d1c7abf05d2f279728644a855ff022db672dfba45265ce6a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb161645388eb6e216ed710ad351828ab48da4208f4e024d8d18109dbf602fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42deec201e4d5d6102886d685afcbef080231991c8677b20bab799757e99bba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1144d4989e6e77ebda7acc03aa93e7a92c2d01516ae81626c04ebd40b5537f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f38b93ee22c50cf326f8ef29db925c2a84c63725388285eaa3e3d9c379eac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2498128d6b04ef319ff24e1eaea6607efc775de8f0b6b2345f8c8d77af7466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28725aa2a804cb357111007495d7fd32dcb6729aefde467dc69468b25d2e008d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc83b183936281f3cb5fe77cedcbb0ee1048b022440f1be4015be23684f744b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2f8e0e68fc8fd5f8a467a3445cc0e4d402ae59e9576780a2f39cfbd06670c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da93d2aae525e6b657ffe48f40a74287bb339c8e7709dac58a016bff23949e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51616a8f2fcc4e40e23601b6bfd2d651fd41ff530b8014ea302977b0edbfa424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28a6bd28bd6fcb76ebb6836664eb88ed4952142de24fdf0a5ba2b3b1a49e0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b4c341412a2678d0b5aba1cf37ca88131eca94fa25c6ffbd948e2cd3fa5c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaaca5543f89ce6de541cd9e00be08f2dd91630c4141e1542cc4e87a7b7ae16a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b904d8bb7389127c47c3b527aabfffa1ca9774f8323b2404f1fecd373ed58c9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f39e0ddef9edf5c2b5b7099eaed77376ffcd0ce8d973c83df3b4d3959c63d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41912c687a25b44549c4591626a91e018c7709df18793a2e55d74145586a7bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2a8c1665e43c31beb952d77fc995631e89d542dbf1861c628efdd235dff49f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d4d188ccd84abad22561dec1fbc6bde9de7d5195c77931af77ec0fdc8e4f33c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af7e28a1d159198257d71cd6d55ecbc67079abcabe055ca4c50e7c23b7640455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dee96a0e62f6339e8da62a80e7711fedd358bccb5f4d2330b95e51b3cfab1347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `645f2c2ba4652d72f34b1d633474ec5be7b8afe693fa762e3d7955d140fc9b7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396ce2a63159321f01102a113b724022fd58b1fa8e08cff8a98e3b6f76644d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1851c9ed73fb7fc0ee45f0c3cb68ec9812417e6a7c1ba3549451b9874e276f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a3fa3d1f4296d2aa22323e80dc94e99b1f7418fc9be80410eb668633e7a3ed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d11ee264763968b5294dc924a6870b18d4748ca0b26dc40e4c1cccae4ce4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32f4cea50bb36fa08a1a10742ec8cc6c6f9a4dd75d84f8a315a151c71c9b793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fbfcc8d830d18c36b14ef0b69c06d27ebd14ac3f8d3e49adb563a7dd6525268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f578abf8d25c031908983afad1a633d44dd487f708b857c71a1580144eecf335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36503a9e4c90868d5ed9c1b187962c161d843e8d7abd70536a3cf32c82fb323c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fccc01d034fbb7fb9a4afecc92fc71bd631556a6e6c937c69ec43a70d95b6387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `829c0bdcc773d8a48d27285ddfbaf935eec9bf41021bd8fa37706a3b18f27dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc0f5b577740a5801c740a1bdc8e9ad06f79fcd3e474067a8ee8e40c9a70369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2f76ea56aef2a10068999efa3d6dff93430717d0e457ec007c11dd4705d10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9065c8a932dabb7f0794745ad53d6d53a308a8365ade675f05d70e81233822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e47afd19513d77440e3ccdf7222c444cd6ef93f4512f1af382e3305f201bed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557babbd8a1d2524b6cf6f78566b794906b4f0cfddec5ca9d6620de14bb761e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a0544b021e1151cd35660dbd136e590901edf3862d3d0af9a1616099058adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78dd2c7804e7d52785f1a601dcc5a9ce8f45baa9640c017ae0ed73103d03888e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320a2789cd5cac111a00a9600eeca79d84dbf9641805eb27f20f1e5d56577611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04dbc471e392ba3446770aed46c4a244c125a002faedf82191d5f777f016f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c26748d8ca0819355ea009ec9f428eee835c463bac7d2df6088f07e83af570c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a640a3e861136ba5c0b6ee5f3386df95539f3027f1fe5b3438a2a136df963543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c31ca462c14903ef202e1d799fe3e1f1c59cc5c8254522f99a5f3bd085c9989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb8a5a277590d7f912c049b3d762700417c9f637d690b6150563853a6f6ed1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5848ed93836266e61754bd5e05622bb15b7cbbd4695ca6abe0f363a6155cb506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b132347d61aa1a0a6c17da541e20bd6e32bfbe7ff94cf6d24f1b60abccd9a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a07e091c1dd30bc34d6f42a912defc06a36a0264e90e1cc43abbe3cf325cf075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f12edb41d1b99cc63d4993cd1e612aa55132cb4d22a4d065dc5bc8f6250c8754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e42c9a5bf2879fec4f8fcbcb1b852bcc275e37121809a40eb0899d5f61ec392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `078f6669b99834c66dc9033e27ebb9df86190c247a789cc80369042771fb48f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f2200bf092ed18a891fed13592361f05f5faae45ea9854df84ad6882f967dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c40ab0e6dc0fc9423d359e3be0cf89d911d4b129fddad9ca6ac7b0cd8b4713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65fe9770c50ec3ccd7db8fdf9c002862ca7a9444af2cb4f837581d8c24923cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417bed669b55fc8a974c6debbaae952ea3fdf9fba8846bced0329c0a2a406ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dabb21206a21639e3c5e73b1b6ca27d5241a9a424586c208e536e25d3247d9c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4562fa820edfe8213d84a7e7d067a33e4047cc77d74ad398f371ed660f7dff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe46805ac5c95dc17d976a81fe0eae0de37ca6bbff0d6c7529b8ac387080b22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d3d0e3a8d26b2ce9be230b138d275c4545c713c78c590f98b18617172c89e5d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e3a9d3b7d736e8505a9516e936c26bde4d64e565dde019f8afb34ed4880cff4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbd55e4ba20dcd09b24f738132a23df7ef36fdf117e22a038c16ee165de21fdb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58c4d982af97e2213b39057691679af1930639f9ddc7ebadbe9c15bc83519a79`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55373899571ba81c553c7b35f7eeccd90c67b552d085faba10ffbc36c5248a2d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33b781ab3cac0650d3f44b325e6f7bf32f0e5357dfa40d470d628b81a6f877f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f58a9b912cada22588d21ec97d0f218d62c90fb421f7cbb4b95319d6b4b5b797`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b167518c135764a0b4d7281abf536ac7eee218326e55d76bc9af3265f537b279`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3b05f564ff25b6c48c56bef7bb1443e345ed2d324f2a09100619b573c88fae5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68c0b4581c50df7efd54ed089ad09f53e06ebfb6af87b5039455012ec0bc8ebe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ee42315db7959e77f1789ce6c75cead8014181ccd81c3d46405307cdf97e7b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca3b26daca193ff11305a4bfb58b26fddcc451336d1c26ceb2e262a0784cfe2a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93be98fafbb6445fd2ec0b6050187efed3f746a000448245f2de08335a5abac0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b8866048f5b26ffa2fd19112e305ba45c3af4181abf55ae79b1f0f4b1b910a2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43849c46e5e14e24c7bea86bdbd986f1ddfa112a2f5672b68084dedd80a2ac47`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `290079c46d17bfb86816a4d104fd6b8ecaf60ff7920cd38f127458e9b7898d6a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ff1fe29576e1b9fa56296973db826977b849b104165fee8c34e77997dd03ecb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2871e88d2db7a2f4c79e95e76c1982a89936180a17f8f04dc29d82d1fa2c23a9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01348cdffb96751540e9f0823cbc87bab5bb724db2cc38888c4fa2d4e32f8fcc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21ab69f5a4a75b5492a8b9bab32f5b4cfb0c050611ad5f4fa6df51bbfae80dba`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9d8b5b50f6af133594a79f54bd5829bc7ed4817b0e316f7b61ce012974d3129`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f40625155cb8e305638aadaccc5f5083dc3d74c64e1e1debfca756372023af1d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de3a174247f6c8d736ced7ed25578db47a30733c9e2b06ed247255690cd01e34`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `595d7c453fb8d69c54d359c7e24d88f604fcca32a27ac659051baf0814258be0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c24588b3d9942f23e0f38f59cb92f1d57a49d7fd3e5e31a4bc7be4f979f1412f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `619caf15c00688096cae5b367d7bffc9009ba951ee492f2944397d772e0234ee`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38a2b65e5d815f4c97d3a9a6fecc2a19491d8407510e4356a4d80523858fd7e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebcf20f7691ca9c88c2d9136438a117328a1938273edb783e2bc74c971101003`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dc457d357469971c74beeab89f589f8fa44f7bbaac22091bcda17106b18a901`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b500f285f9d9fbe0680fbc7e15b56b9b1bef270812de2999eef43df2b1fa3fe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d32e477da5f28c190c91d6222a65fd297b201cb603bb622de363ddb6367dc1f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b614bf48cee17349be4657327875d8c5dc2a56cf541ddf1e9b957364c25d2fbd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0aa8624bedd4dbc93230c9833079dd63b052e606860691e193e5c456006b4d9b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d51baa020814d260c9991be302d21dafe602149d5dd15ac1f971db1969261a78`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4420cb940aa774f9b936059e94531897cef0090497dc2416ec09a52848aa02d5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fce490681ce8eb65fb79d31d1b4a1e555ad3ecefec66a28edf99365c9fb25465`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `492c88b10c007b007fe6e3a302a88021953d7a929a5712b6907f23a871f5c63e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dbc018cc5d3ba14f0d9350ca1f60a01a49fd55a00ceaf03703c6cf258d17c82a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d310810ed816524a8603444aa28828b61467949b7483176275a7dfee36a94b7f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58b688f253f61614fcb5307d01e2349ad5f978080d5ede0b2cf7a2a2a93763c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6c91ffd1164845948dfd899a40831bbd6923bd8b90efe3a52a712293dcacbed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a8a7bf14fa78be733cd610d9e6c28679ac8eccb285f679e216fcd5f1e1493da`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `277dae6f621193f3e10df8261529a5161d71a027b30a5bda19d2f703e96ca0ce`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9da91e150e218242e033cdd5a68fc32254fc31d07603992febc7661b424773f3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74548fb8a373be68f016ad208b0c22971761de9ae14bce7933af146e0ddeb649`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c465fa6d49f1cd12c8d22d89b8c9f6277547c5f8d520c340255ff477ce03535`.

Go repeats each RGB byte, multiplies by the original alpha byte, and divides by 255 with truncation. Each product is at most 65535 times 255, within uint32. The theorem rewrites the result as p + floor(2p / 255), where p is the input byte times alpha. Alpha is widened by repeating its byte. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L60-L76)

The registered comparison passed 65,536 tuples covering each of the 256 by 256 channel-alpha pairs once in each of the three RGB positions. The XOR permutations distinguish channel order without requiring the full four-field Cartesian product. It also passed 60,000 unrestricted four-byte samples with seeds 17, 2718, and 65537. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/nrgba-rgba/check.go` from the repository root after building the registered Lean driver.

The control passed five fixtures, including zero, partial, and full alpha. Dividing by 256 failed four, including red 127 at alpha 128, which must produce 16383. Run `go run coverage/packages/image/color/controls/RGBAConversions/main.go`. [Reviewer control](controls/RGBAConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `d1682be184d2a4c79ab7da91d93f2213d258a8de22ee5d3ece1793a649385aa5`.
