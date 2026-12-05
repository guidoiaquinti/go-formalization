# Independent review of `math/bits.ReverseBytes32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each byte to the opposite byte position and retains bit order within it. The native controls distinguish byte order from bit reversal or a partial swap.

Evidence SHA-256: `bb3bb78c2b942f9c24d9ee1c9b0fcd6c874f16abc419b6e6d33c03e4bdf3b850`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reversebytes32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `7ae77076b8cf9c3377c1487301bd411b4e917db777398b4225bdfe0ee8d02182`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a1e6d0a9afce4741789d0e0c098f82c3cd681057cdaa1beca4b10d22f81ad231`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1e69604c4a006c82fa6e16cfd16365a20e8591ed13374225de0e36a203171630`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f1cccc945a85b85a944c6bcd803d68a5d3315b20efc42a46723526b29f0ed95d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `2ed90309135684bacbcf4652b24f6d916451ec3cb1bfa82df68b3883cb7fc985`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `faae4448fd39ed51c6b33333ec91c125ac92b4dac2c409725d32778e9e0e3a18`.

## Independent review, 2026-11-28

Go and Lean use the mask 0x00ff00ff to exchange adjacent bytes, then swap the resulting halves with complementary 16-bit shifts. The theorem specifies that every bit moves to the opposite byte while retaining its byte offset. The oracle extracts each byte and places it at the opposite byte position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 130 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 32 single-bit words. Both the bit reversal and identity mutants failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `69ea2b2681f472395c37c77437607c3c7668ab9bc31ffa0d318a7c25b4db11ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21da2ef0abac1f246fe35d799b855cdd16aaa60d4a69ebb73fb42f1961c580ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030f00dd178a383843b4c77a7e5d293a520f9d8455b473b4c320e316434035fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a7a2865f38ba242afccfb4046cf4c849191524c0112a74b8eb4bc31cd1a3b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6af4343288e3cbcd606f8e1935ebc92a6fb3c48de8d436d52f0370fca4173874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3dccf1eb52b2be72496d8f32bb02416daf9e403e957a21fe7de7c5f793d490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d166882afcfda16c0a4cc3db82928e8a16d1a229156e0971c254453c3d80b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adbfa8d4ade31852fcfee57fa90867b32ac71b749f45887c5c7e60a21a861a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d5a8b546f3961859cfd1b549d95434af19da9040acee360b9a701a8eb7930e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774a4cb576fcb34f499c1c42d259c5a12a267f4d33fe1e8623c33cbd7fc7d249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756ec241af1a5c75baa04bb059f4fde9fc118d515ccaf2a0ddbbc2beaae1c6c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `919fd77db4041211f58f6949edda34bf5acf0b90eee9d64c9b6eee27f42aaedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ace6d303d9dd3abc4c5438046fe017c343442ef036248ac06a71a6f3dd485972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cd02d1eb4abed640b33937974063df3b835fc7e5b578ab57c951d8974f7e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055ec48de9d7079225656b2d448b6eb7f3b29545ae8c0aade84d6ccf14387419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5abfd3ddd9f002fa4b8b5da795616c2c76b6e56effac5278d890c7b5ba69f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ae78ede5f11a5483c3740cd2eb6d7bcd57bb3ef2af5670e0c1ebcca4b6c7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a610e90ee13d650e342e8a1c80346736cfd92fd058156bb0a64e1a334726e6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa897e6f1c06bd63c0f98d5350b7244d483ae4130c52883ada161e1c3c8ce683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d523e1a364e68537c8d054332925c6c63f67bdbdbd9569a6b3cddcd77dfba9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e846ab1c4e0649f4a88e269086efd0e75c6436166be2c3af47e62a63dc85f891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b6337d0aa2aab6f045b1053a89420c7671499becdf90c06800e82f6e9e49f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961bff8f0fec20cfe243293072aeb1be58b325634e314532ef57c718e7b9ab9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ded69370350b3721d406b578c39660d11d8462caf4a07225801eb01b775490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `082043a6b264e4707600614880f2d7b8f79c97ca62f148ec70ed623bdffce6ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2efc5a11cded6aee1012d8a689b42f03c8e511d627f525dad0cf57e7033a116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c81d825ad4272515351054fd09df931bee085984ec2fc93ec37156397cf72b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe032755ba12635547b4aa179844b727bf2635adf8da5b5ebdc172ca4d2f233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892aa1c42ec0481ea6202bab5fe880019739aa72294e191124d689d0f935c768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca3e5cc29e18608c483434491383a04be3cd5ad64c05bd0bcc8476bd49aaf6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768c15a1fb8beae3ea263db496cebc4e6ac411c548de6d81ffa995dd0cfea924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1633b8892c4259a4f3598a733fdeb173f17882494b40f630ba2269ceb81b8126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29547e41f168704ea41e39e4ccd9a2c0a00e2a5d53588b69f9ab02b24d6ea762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37636e0b36cf13b16fa54c1b9d3a0181584c8b28eae69d20f5aa17b6afe1de76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b27e1bf30382f026955bc10756a32f062d8cb7ac71a6e0aa0e07427077332c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72689f0618b83fa66c8ce3bba44a3b155982d5d373aed9d8d8c684fcbcfcf9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af80be058939d63fb8b9ddd64af376902d6acf13e2394020da26de10bfec10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5863384f8fa0e9a2dfc5f6cc28ea0e41944c19b553e322fbddce06764f0932fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `829221fc7a376fd60083e3544c4fb812c09e1a7f86b2a86ebd2ec7cbd5ecddfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fe262a2afba0a8f35a22083aa640cb273c55c0d62ae0c22a4cf6cfbd0fee9e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6791e28151a0443bbc9dc8b9acca96c1702dfe3cbf8f18138d7ffa6c90be8bcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ec6021b8b0d0c6a1b351f82b18ea7d0c80abe9c024c9c0d36b3009bf41b95a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d9eabbb7c286e32767fe7d6120f24b058e2e1cb9a45f09ee9a823c8037149a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74ab98d5d431a8d0d6c895c2f751f348c99ecaa79021a3358f808e15d9f7e4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4772ea7dd70ac225ad6a977baee151e1527b84cfed0bc92adb8d4e814bb73429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf841465c96e2f711625ca1411fbda41c9ab60023c3153aff2d43a9508c48156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6c8ba67ebbbf2639247f4fa554eb7a86360ae66c142b5bedd1b1d581e929f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f68a093e33935e271f239454b9fb2bd2dbe86410d0d3f21ef443a394e0f9a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bfd42ca64eb54a981db95c543c7dc1cf66d15593cbf8ddf42229eb0086a81c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b5bb3c1e18a5fb6ced30a2669c19e198907168a7753fb398864de580b9fc654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cc519bc4223cbc253d743fbad88678148f419d74df105ab3b88d03244de823e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4395eb676f538c5187f645b37353684adb7bbc518ab388172b1bb3badbb31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b7ba6225f043a12beeefe8f3887fed15c5ac9faa87d46021b52445a7eae2428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07f18d62f9ab4e7e3972d80329e548094b8fd4573b375aa4a06899643bcbe8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `379df5e050b1169c0362d8e7d7534abc0bf90408783e80fe81286b058881f768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ece5b6c8b2215a3eb39588a04024b8c2d53718816536066735609327675ddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7077768dc60b71424576a0664b814682c4de62bbbd150364573c4341e5b3ab67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11d7eea5d54de8d06d7b8c37cbd971a7f30c8c5b0d3f75f1f689b4b064ee7b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f15166376ac4570f27a348434ee57e283fcb519bdcf5f37a108f2191f981bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d53e28f6220f52d1d8ca84f86c96c3dbc5533dee3e670d719cee382da34549d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0bbe15156bd6b2ecdcc89e3c7d40287da3fe822a7712483e7d0584053b5295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74bc82a90eeb169293463278822fbc8247f62b4b7fb9d6fb8cbe2b48520b97be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277bda0a3e106e3c43e0132e94e128784d529e2ed3cba07d147402e7d1461ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3469f2e1a4c5659482bacc9ae819bd77484bccffab58e07be88b5d17f6fabfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ffd945ecf2e28adc7f1b63e51fdd32ed61aa457c00c057ba2de1509924aedb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3554a65123361ddc573b248c61b612ed7e51ece9371db679ed1fd921253ab2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb38010c0dceab9615053acc5ed12f7c039743aef07877395e1ee3508cdbf7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab9b82378c8b2b8e42cfc35a0523d47e232c09ba50e0bf508acaa022c9e76706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac8d207ec1265c2fc55f114a05b8a5c148bc8d1610c16c3ef0cf5570d5406b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ed794dbbafe5e4f7da2b09193fecfbd084c9960de9aca4b0ac67b8346673d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7e29439d39d091067d3239e42768b99116179193b26a6eb1185fd3a4f76b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57bad36474c2c302d8e444d111ca9dd7c8f811c37a53bcff7553076194467915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7fbed488a44c2c52146e0aa06fb39ef98c0fbfb171ae245dc484ff54c7b343e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4271c9afa1dbfb5d659eb8c86becd52d5c9c593023a5680d6da20d8a28667393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a2a6d97f9ebb5fab7b287881e7760b430dfca2713a9566bffe3402bf56c630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffdb537d62006c5421fec08cd699cfa0e6b9af6fc755c31e3fab4131acefb127`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44a61a8c947455d8e29f8e2e26e6908c89844a8f6a13e891fdb245f254c9dae2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd2bf2bb30d58634d652132653c96edb5768070490030caca19f6b35b6219825`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e1a3cd7acafb743dbf265bda7ec43ff45803a5bb6f9f5ec02e072b41bd7a967`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c97493ca4af6a28185c6b2e6ef8dbdd70b7009dacaa0c35d7a6ffe982770be4c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9b412b3ca9c9a46d93064331a258fab3ecd0a06a90b18b28f6c1db2c7f18470`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c9c0d4d923fa55611d2738d6bd06ad2ab55bfe560f3ff4ed9ebe833a686ffc6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `841289b69ce6999fe8f9235412856c2258de57006461eb6fe81dce09189e48e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec19111c0d68a6c7b00ae4fccd5b43f830deea5a67bb26bbd67a42928008a0b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d86def1180fe51860987cfee709bd159421ba29f785d74ab2b52d81cd8f24bad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bb0c16f01312991e98905d09def8b2cf6ecdc0850b255a65e4d92a51699d58e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb82f5a2f39ae235b12b3fb4764eae5e03b63088ffd0ad243d20292675de85d0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ff2ada27c2fcf5e714cb09fd45bd7081a7d6a392ebba7bfd31376df44ad55b9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47f36238f85071fc3faab85bdc34400e3444a62f633f34db372c37f1a78ae114`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44ef5bb299133b89b3047b2cde0f79eb5c32d42485ed4798dfc0ce1c291e014b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7603fae41de7a32d645ac434d288a4022be11603a64a64ba1b677fc06bff3da4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9493a22bb3c8f98fba51da5bbe45f03665a89379b159395e1f2e5eae83a96fb6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `625d12ddbc0fd5f26c6004e0d77a6f50c58a5e0f23361a7bd5e20135c5e275f2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf6df80f4eabd4cad6938db8cd8fe87e0413c8263be35655bc8534c8529b3a94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b5559d8371651b47fcf07ebcdcd7dc0b4330ddb1b861d0d16ea84daebd225ad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c0afa2d41cc8966e509b8c5ea86d1e4bad1fcd05764a2cdfad5ab7700cf2c4c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6499abf02b9c6a91ba5dd4cbe7c66db60cb6c904c48454bde8953d2549ea1bc8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d45cf4f3d8bde61698fa31638c96c9d87681cc6dd7b638c12a5b18b203bc105d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed2466baf4c64d16fc3429f2666bc55596500d57f522a968d8663c7c295865ed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `866da10a1c4093ebca2e4b24abaefbc340af57381cdb1f5387b639b077890b48`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5a6c8e7b9a07eeaf68e284e99ca6d52097227fca74dbef7340498ec8e507fe7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `524950f530d1d3525c7e0e83b8b8d4bac32add71470c1ed32ba201c967f1d1b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84103d60b5255dca25f271b45eea613587904bf5ba915431baaa605a04e34233`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e91883fc0e85901ab0b4124ac72624683010d746992b4b12b725f3e4656c92db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53783a97e79fcabd97d17d208d0e35c23218a5e6b5764d03cd6c6e251fb672c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4a63811922102106807cb1438b56511f251ee7ee85ff55275775c82eeb527b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cf47ed7b7ef86fad63aa9dbad2dd802bd1b9e617654ec065b947b2ac9aa80ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6cf953036cfaaaefe52fcdfe43092b59f34490af01f6138bba69f19cd32e571`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b555d8031333dce80481345136361dfaea8c681ddf8af138aca248017219426f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6639d5c512c0a3bbbca7c3ca165540ae2a38b9986e6c3ab554e555a47066dc52`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfa275058b402fc83574bc500aabce6ba9e4e0f3dd27e5438500dcb256cd29cd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `275e42d7db802e1942c674443ec9b4821b1bb857074f0456a9e8646b6acf4354`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d4fb8aebe51eb9b142e0087c885f17080e3191ea689946431cad6f1d749102e3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `63c916fd506066af4ddb65c464699c55ad3e1c4938dcce1afae742b09e04951e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e04bc46dbdfab8c6164e92aa4fd6c5909f4eb6ff2882c2d636d5e24101595097`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c198bac7cc21ec19b603e95ac4bec0888e650af6c3ca8c3b70f8329ab8afdd68`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `946024057280dab11340fc5bd4db45b1d95239d4a5d7e9bb01666f2cadd23d2a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ba0ac9b2f8139fbb6b98e200a375e1561989251c45eb27f839c27192f4d925df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d3345dd0626a854bcd9d141cfe54efa7872bce6da8fd4f873d9bdc97f001218e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47e938a34d1e720b91bf305eb9c24900f1973efde01cc62f9b75ba66519408fd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `60c50f2a6bfb57c6e0ad91836ad474d6ab0e21c2fcbe2d47adf8952264a649f0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1847a585bb8cd92950feb71902b2354a64a8ce75d752bdca05b4b105bf4d323d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b6c9b03ba55d37aae730a00009a9e79e3903b969b4401551667a9a25dc45ad59`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fcb52143e621d36ee80ff0aaaf3b20992450ff3f1e4f06819c318a0a3a2b9e8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `90b5469dcef3c05af9fafc4edc2ed676d01180644f9170925a2f1456b8e408f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fe2c806d4704aa1538d9e3c9c2da9a74fadd6c016569386aba0c78fa997daff3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1372890f40842075970ae87aecdd443e413d4e65c4c09c1c4eeebccd43f77aac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a3f3c8384b709e64e5f66eaa4df6e5fb704f1bcca5b6b36e7a51bc89d187381f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7eb0823dc282c6d16a5f709eaded94227a409d081c15b3fdac7482d1fe5f6bf`.

The pinned source swaps adjacent bytes with the alternating mask, then swaps progressively larger groups. The Lean stages use the same width, masks and shifts. The theorem checks every output bit symbolically against the opposite byte at the same offset within that byte. The claim covers the return value. [Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L280-L298) · [Lean model](../../../../lean/GoLean/Math/Bits/Reversal.lean)

On Go 1.27.0 darwin/arm64, the differential comparison checked 130 boundary cases and 60,000 inputs from seeds 17, 2718 and 65537 in each profile. It uses an independent byte extraction and reassembly loop. The second profile disables intrinsics in the driver and `math/bits`. [Go comparison](../../../../difftest/math/bits/reversebytes32/check.go)

The reviewer control checks each one-bit input against the output position in the theorem. Go passed all 32 fixtures in both profiles. The identity and full-bit-reversal mutants each failed all 32 fixtures. The control runs with `go run coverage/packages/math/bits/controls/ReverseByteWords/main.go`. [Reviewer control](controls/ReverseByteWords/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
