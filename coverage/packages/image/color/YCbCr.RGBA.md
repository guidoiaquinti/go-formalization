# Independent review of `image/color.YCbCr.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes native precision from byte narrowing and checks the order of saturation and alpha multiplication where applicable. An additional Go-only run matched integer arithmetic over all 16,777,216 byte triples. Expanding the 8-bit RGB result differed on 16,713,409 triples.

Evidence SHA-256: `b46d0930ebdeea40218c5134fd1d3bfb7086ad0aeddb2a2fa544b836850969e7`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `9400e61e9d29a278b8fb804068fe8cf6b80ae8529a034aff601ab878c06965f5`.


## Current independent review

The source preserves sixteen-bit precision by shifting eight bits after its guarded fixed-point arithmetic. The theorem gives a channel clamp and opaque alpha for all byte triples. Converting to eight-bit RGB before expanding the channels disagreed on four of six native fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 196,951 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/YCbCr.lean) · [Comparison](../../../../difftest/image/color/ycbcr-rgba/check.go) · [Reviewer control](controls/WideRGBA/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected using Cb in the red calculation.

[Model](../../../../lean/GoLean/Image/Color/YCbCr.lean) · [Comparison](../../../../difftest/image/color/ycbcr-rgba/check.go)

Previous evidence digest `2f15b207e8028d1a3da5e07443b5095afdfb7ece9ab2e2dfb7dd72df3794b4fb`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8f5ed3aa4822636235b4d82558a39892fdda285d8afc614a702bff062a7289d2`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4245c9f15fd59b120243f865c08eede37826671bf4a97c143bd8813aadee0b93`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ab762cca329ea08e29a7caba5c97683b4aa49e3f09b0bf6b3fa27d6418a36436`.

## Independent review, 2026-11-28

Go uses the same signed accumulators as YCbCrToRGB, but shifts by eight and masks the guarded result to 16 bits. Lean proves the corresponding saturated fixed-point result and opaque alpha. The check covers 196,951 boundary triples and 60,000 samples. The wide conversion mutant failed four of six controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `a28ef76e4eb782da0f71156ea330ab3e8db068922f17d1e28186d3c8971db4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `390fee939d90d9345610ceb61a5038a21599fef7effdd3a1cfac4c59427ff349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6991f5c415575c63acf8080637da0491657d5181a36e3b79925797493dd6ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30bfc1e6739af02ac79632e71731b20182b5e952a15f2cf6555712512fc4c4b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acaf361b2ffda7fffa9e0dedaf2fa31bbb6bc203a17a6fcfbc18464d8cd706b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f8a118ee795fa5046d015925d2f9a8095b94a75a76432b7aee9c27f88aca763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ec9029330659f44f5797f48ab7810498fc35e4ffee1aca7407f4836523a7169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ef63478985c9fec857eeedfbcb58e2f3e698ebaa9a97b2fb58c633b8df6b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e93afd0cf192e2e26aae3916cffe1a54d2dc992a9d32b9cafad83ec8461bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75d2c8448dbca5c47806ff64999c70dacb9f40217ac57532d521a44d2202f101`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a887dd70d4b52ee6087724cb0ece703effd7bf9b2de3f80c25507b1b9cc7f70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee822753fa7512b6f90c9792634e00345fbd29cb62013a90e7792782a362dd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90bc3695b890a6c41745924f36cd36aec1a74777cb1782df93b3c7ee78e5cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d685e159535efb15cdc4dfbcc35382a4448988f66a010c95a28ed110ced8fa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0344f98ba6d0aea7ff7d8e25b92455f1b8fdc7d91f18a270537517db5db13ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1962994928c2fe44715e90e8e2bf64bbe1294f1f3a9d6d37fe82416c178d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db04aac2a0e0378b53394858d7ab63826fa106feb41cd2e43955d11c17722dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6feefadaf03e3cb349b9f844baa19edafc63195790febf54f2b21faf3ab4b97d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c51196d1b400e5d3df09d996af21d9f993c40ff1919ba70ac569fa554ff2484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7705f150b91b3fa038097112fc6938a188d3f63b5b6fea04c09d650777bee0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ca368dfa8b57fd4a7858f888756953e8db54d1bbb726ca2ac227850b532681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d71a620d20397a363888490059badd05bb1d50537a458c4a28026d2860d10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ecec64e856e568538178ec1ba42987a31f4c221d11fd09e47a9ea532aee30e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c1ba2cdf7ccf303ee963dab7b5c499928df61e7a8d0f9d714868cbba80f229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d856f8545c1c80d36715db7bc2c0234cbbf8b8dbbd5b966d2120703376f954b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b51357ae779986fbf9fce6e5de7d2459c2cd0b4a48184c54945f1db027c3bd78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6dca72534986ba5f535cad9adb987c30e998c109f2567c68108c54ca63af3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39515ef239013bada5c5185a67a2142129e2fe85765ff77c43aeab00b1a9241d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6134a22243a59493eab50087ec30e6a56dd445d82da744d2739c23d822f9530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd8a5f35c8b7879c4bbeb24f0c2b43c98967d226b8a22e5956eb4716c5eee74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f95663ba29e4ddbe84e5fc5b2018a757259ab9fb609f224e8f2460c5783f648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a9e32d697ebd37eded24d751ddda3b5eab7f1843f5e2b0dd8f2fb917ff99d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dedae9f4e8588d515950521c1fc35ff88dab979416a8453346365247ed8c41c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e5abcdde16939b539b65733b61ca5ca2ea4650f515046cbf4f93cd86544120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `389b2a533bd62e78d7e0dc3037747abbe2e70768be9dcbdb1f99cbdf66674663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd62a2edbee5b0fc13238ead818f595dc72d87c4413aab60960aca6c68610ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888a4ce76eb52273a14ee385143eab89ef93e6e6ee0e39e5a9b1a3477b3eab37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c16010bb5befb5ba7d5a7748918698855d9d3e47a02f4426196fad3a2e2400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1da6d094bf1cdf988e7892c62e3c44c350e95b1a38ccb489ac3595873a1651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7546c706b416c27c1706199d44c76d330993c32308d728b72168606b609196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c565163743e09493cc0b47f952f5ff37ec79c52b71ce9d9d5a1ddd568d7b1b05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e84479fee3df81ce9bf7070db545d02992d1f7fb90ea341d8bbc1c9c0510220c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d175705ca093e40b00ac7319433bf3f91e247915f68b79a3b69413192f4d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb783a95985d0cb341fdd7f85e2693caa6ceb8db331b99234c11168b958872c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00542737e520dff8d4208939f34c3ced1fa6b6c4d53c43aa9a1c343c2b1bdb0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33517a58b1199d9b58660021b3d8ccbf53c6fd2716e279db027c4434f72e0188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e807fe838b469fea609409894bce03214889e8445c097c65147255bed49b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ffef604617ff117458263fc89b707fa1874202cd07b37b8a069bb89e34a228a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b948ff5ae8774d783a7f540921e261219f6727bc5f94c7dd89209af634735d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee26fe9ddcdd37395d8f784a97465139c6a174c5f26aebd0f4641381ef0b15e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195e0ed590c82348990df3a98e2303b5cb8cccd0093e52414163757674e08b87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabb5c77debf97027804ec80a54dd79d12acfad714d39966c70d01df8727d91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce4cb65f933c5d1711d59f425e014d65cdfb80a60e806882fdbb9b1b9af6f719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720b16b3c139b87f3fdf86a8c50823185a29ffd1795608c3b9fe0cb737fd2119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6733afa32d66cd64849d0544ae5eb87f6b25b38ff00d6189e292d351331cdf33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5bd47e983c73cb37c6c9fdf0da20cb33afc979b1ce41d121060f9ac5a67ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd9b9c0aa6ce5006dc3ce3024d857f0f9dd86065c3af5ef25708d9ac836131c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150b9e1a1f5170ab6db67567a85ea84e42d634ec6aea755c2a289abf8c5acd61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e5e46a65b541df3c270b99b0b04ca5292094da73e80467b7892bde4e55bb7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209b5f8710a02281e3854250f47f6ce777b5d71006ac75a798470cb233c28d59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f2dab0584343973b18b23f730a8839d526b3c5438fa21560014cbda1a7c697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e40fa0f262671efbad09fc34f9d0c860dfc61521ce11036913179355d8a08f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0508cf6998c6a52741b635e6059a903b469d3f8362fac052912cdf69e61ee6de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f153056cb6fd9712b884bef9319c8e32ee4591639e017031234315bb25763aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025c9fb37eb1993035ca8022ef11366838bb883f432f95c17cd6b67dd6b77150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744c4fd5531cc95f7cb2bf33b8e067093d3dfa23416a0692a5ee51000ac3c7cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b8254dbbf1655335a8611585affe15a84584b755af7fff4c368bf21813577b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5cf76759c98185a8f147f4ede0ba6f84eda09ad8db94a50278ce8d8aa4cab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f81074ea4215acfdbe98e8af920a54d28a06a98e879f219cc213d7f5cc39e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01862f34caded11d338dd2a8f4fb3659eded480d05b6cc3a0d3b58e235114def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ead80779fca0b914d7430238650b49a6283c39cc520cad1251cd30ead20f80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918e5599989a29f0bee81135227bce87b79517dc163555159fc2cd7fe75e77f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1e07822c85c644471d8a6f8cb8a3327eecb79c7d39e1bb1db339d26ddaf0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c11683192ad8343cfac9ed046bcfe389565481ce76a18a5d1157c7713cc9b4cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854cd6418650ef93f5d98d76cb6e567bcdc9f212a844de20ed810103bee21144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed4c2f88aa8e97196763183da814a269be4f94027afe29bd74ceb5b08ce887e9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec85edaa967ec74f565475e4fd56f2fa48c0841867c212bca5265ca2c75cbd06`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acf0ffed6effb2c1f774d2786aab22e1516370cbad40328e913796635b23f658`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ec63a535d304e58407d68bd32211ed64d6431733b2e600d42d283767b21f907`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fea186e897969b63746a99e2eba4f5cd201f2a95e1ac2fe6f1c165684d5e0be`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd5f1919eec663dd92459018ed051e1c3a98f82e5a2ceef8fec168c64730c6b7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb93cd42612bee090cae25adc9f977c629ccc8da3133b70a555a41d0db9a5c67`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2931053827cca9179d297e82c74c5ea1f88b9d83b7b5df9415c491f6190b90c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `388d03de6493f32b647c09855a6c07c3c083d848a0586f36efc67546fad6f375`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9f7b4cfef47ceabea4cafb52fab3e94a95397cc94c07b31442295ad7c5db555`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a18cef99cc77bd147a71fa043d4ecb6e4963bc4f1d5bbc4277a990c5839eb5b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed97596a8a9e4df00b18997c813aba8b866666a404b32f23255982bc1fb4fd9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1a2941e233caa6ac44c51193c3441a4e7bfa6135cbf49a4baededdc1e366967`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b78361ada53bd905d5e56b12feff255a1c9a5def85b319c4a9fee94b03c50922`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af84e061e29adeed24130c1a8a962aa24b8653b7096b63579ef4e36e227477e2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7eeb5e88497b650456e99b1cf4736a81d16123d6c3af01a32d058a187fd75178`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be2d73dc34202416ed15b0476777b7cba8a49191161edb19cc2e290f341bb7a6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d7ec3e0980e1019af3d3d6b4bbaab9e84df7592c465e4537580fcbd060d2d53`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e366b9afc875e465ddda22827647526a32723ab48d93965bac9cab022bcca043`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20a3cb17281046972c45348ec5f4981deca1b656d5c8efb9b9631bb2618d7bb5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `098be42b58422e9d32e14f7b7fc93fc24835df3aa1c4b8e10e5bc75f98010e0d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22497eeae928b53efda8b3d6c905b341baba505b2c7af1a93a7d3109b34d8830`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bb730728827c84d099979d8d54412c95871c2c03a23336308f59d1653f38e39`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c662d1856e578bb82c28be9bc8b26fe0acf0fe59af7a68fe82abe2392ec85a3b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffb6e70a3f0a3f9c495fc01a876ed5fc34339f229b72d1027bca6713a49ca65f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e3ce927d073076f8b054c08209f2122c7c103c44cd42e3816531b86e7ae6049`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2256d466cc8dcf09c53962bf54993400d6909ef9fb7989724d222cb45e33588`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ee5d0638a7a91cb38221fbccf98bdbfcb94f264845a7264c7d107c2e802bf8f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e92ac902a9cfeadb497aca89da90f304b069259bd4724eb24d6770836e8865a5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93c7c88312b0d4e2e7bbe9db074b2155b2f8fb01f4ca489f7357234438b02b5a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12a23d5e1214d88aff70ad25fc4c93ee303393cad183b2744107f50b8b10a685`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e08af661f8536948a1448afd7c525a519c7979e32328f06c54d8ee284ffc3db7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e800187babc81feb77ecd294473876b0622047931f18fdb19d8bfb72b87f0948`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8492020ee0873291dd7d3b1fb202db6f1d7261750ab279322f7c20907016f61`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82d3cd2a8c5507f5479bb08281df4d19a3561326de5965bad35be07eb74fa4dd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e08faeefa3d234af6a8d8f570cc65d4c9d79d53d590477a18ed698af0b2cf725`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cbec1f8d16a993219ab83501676b848173231bdca0e52b21f43d28654fd35b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5105f50844a29dab98a6a351292843fb385ff3a83423393dae8798986b093bdf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78b77e2a8fb12781f26c376efe0bf7ab0d7bd218a62339164be2ef30395d70b8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0df6a7847d290ca6cb6ee09bc05ceddd1c18a5b19640d243dc1e48f2a85db9d5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1154855da7a47744580410ff7d58da09c1d391083db6e8f6273fad7b6a836b6c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c8964e6b21e8cbd709834b497646e4a3f12f9944c3b4d8008170c11e12e9da9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3b3c40a502435bec7a7c83586ad59ad1027add0e962a0bfbfc0aea5b8443970`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `658769abf65a525278a60a03361edf212ebaecdfdab7cb01fee68fef5dd35984`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `799f311239580fff42f32e0227bb35c422071f836b8d6eeb07b8071a2eb71adf`.

Go computes three signed fixed-point expressions, checks the unsigned high byte for range, and takes an arithmetic shift or saturates to 0 or 65535. The theorem bounds each expression within int32 for every byte triple and derives the floor-rounded chroma and 16-bit clamp formula. The output alpha is 65535. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L171-L225)

The comparison ran 196,951 boundary rows before deduplication, comprising 343 Cartesian edge triples and all 65,536 chroma pairs at each of Y = 0, 128 and 255. It also passed 60,000 sampled triples using seeds 17, 2718, and 65537. Go and Lean agreed on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/ycbcr-rgba/check.go` after building the registered Lean driver.

The control passed six explicit fixtures. Converting to RGB bytes and widening them afterward failed four, including (Y, Cb, Cr) = (0, 127, 128), whose green word is 88. Run `go run coverage/packages/image/color/controls/WideRGBA/main.go`. [Reviewer control](controls/WideRGBA/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `881972d528339dcbc20a203594aada7639deefef248727e1667760e9de31e619`.
