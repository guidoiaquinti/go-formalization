# Independent review of `math/bits.RotateLeft32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps positions using the signed count modulo the bit width. The native control distinguishes direction, logical shifts and reduction errors.

Evidence SHA-256: `4573287785f35e8eabb3a05405a297e92eeb8aa9030ed8bd57a1791351c13508`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rotation.lean) · [Comparison](../../../../difftest/math/bits/rotateleft32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e8115aff2f45e208c4c38aee7905de0b56cbeb58593de9c414f84ba71aa77ed4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b71ed134bafe91d8a5454bdd0af5f0f85dde1c395644a6a599b43f277c2a5272`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b3649b5731d02c120a41e8729337014374c0db8fb71ec1db114af111fc9efbac`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d5b72418159ba860a32b481524cddccfe7cd5efe66dd2b955adbac08566c3667`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `796b7b96e4d6da9773c16ca509c54f0539f97738a0f6dc0b2b7b1519ca1e0989`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `a3f56ee5b924f91a8eca420ceb6b44cc4754b3ab62ded4a2747e9ad371d45d03`.

## Independent review, 2026-11-28

The pinned Go source masks the unsigned representation of the signed count with 31, then ORs complementary shifts at width 32. Masking keeps the low bits, which equals Euclidean remainder modulo 32 even for negative counts and MinInt. Lean uses that remainder and the same complementary shifts. When the residue is zero the whole-width right shift contributes zero. The theorem fixes every output bit from its original position, and the independent Go oracle places each input bit at its rotated position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 828 boundary pairs and 60,000 seeded pairs, with 20,000 each from seeds 17, 2718 and 65537. The control exercised nine fixtures, including negative counts and integer extrema. Go passed all nine. The shift-without-wrap mutant failed three, the opposite rotation failed four and the magnitude-of-negative-count mutant failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `82f162f77992c8c989abbe8992c5df072fcbb05d2107de1e8b21d8281a3a44d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9313e6197ac6ff92ba76f498d650f627a19426586127511262a8f731be58e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86047c2df0b4efce46979e17e1e3f3281137530ceda16096df1278285dbca7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5974660a1a0fd51df4cbe6a30df06c669927cfc545755be351fcf127acaf589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c3258d21e46761443645819f50357cbb2205f3f6db87b5073d4f69181a0ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b6cae23193758d53a3c724b879fec54b495346605868fed84c5b47058df4ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a141c769ac9ea6d4ca86da36e78ac03837b3f88ed10b4ab354a2ad383ca58bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde37745dc360b9bc8a23d5921a030f5aeb452d3355485e36d8766720f828ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e68eed1a186913667bc3316f5cbe3c6ec1a75eb3cdde038763fb970dde046ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c4de9e5aac81e04def065030ae3d36eaa29e0002e3c5d6241da41823ea4754b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526c796ee77ffa069a6dc57c5c22f4600818b4532e3e58bccd87efaa3b213e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ce1678bb9a36a589424dd8625b0f16083cc6b8ed43f14d88f58f74dc2df985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2590a9e0e3b16c737cc6ccd3fc9c8ce060fc2ee44eb97017262f17643c6dfdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4146aad1c9a8519b20688ed5377544cebea2bcafed7032039c5d75466c6a2d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70e492c3a5814f9dfe135a7aa99d50694411683afdec2c1b4cc9a34258d0e9e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716517deea969091895e5f3b50097099c23fd8619218f99b6134c6718b828911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8066ff5a11bdd825a82853677fac9c50a1810839aabfdf6ba65eb20c1dbb5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7054e053253870f9213fb3b1acdeaf4e019884148af8c4ddd5f01d95a0da2608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21c85a38283ec5a6186d549bd67aaa0c4f1d7b93b184d31244d4f6d44387165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285f49bdb78b5e8bdbaa454dd94122d91ab50bd86c6191c9b451018f9eb79ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6637bf07e5522120efea8e6c0908d9581d97140fe8e298761e5d6ca75e10f045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d8c1eb0b437e597a807985407b6e0502c5c4bcd8f49685eccc7d2905ff5735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f6f6f619709b6f8cb5f44e3b38b470069a17d58fae8aa334f2bf74e33a05cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ccf3f1bfc63ec0801f2b65f8e78063ab5c24eca58c12bd7d6bbd8c8eb71d18a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8477d074e37ca9b98a0f5a46b210a071c1f4b0046d39c7b5ae6ced36556605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c709cdb1c6630a2c53a2bc57b0932a4f424313abb78088e15b694fbbfb6c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abf5d135cc73b7ec7f91406589d4925a5364ec0be4418b5b9ef1d99fd39181a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8c15743890559812e0fd9e1327259f8400be1cfc5ea2dee206c5eaff975a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93f4e67e82775a5275a038bd252473f90d86424cce4b96585b23f0725590b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b38c6fbec6a3238304f24b8e89cfcaf922eb846cb6ec5a89efd7cb05db640d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a1161d2c2ace7e2cf47e847f1ccb0894cfef7949c672ac2ae706f6c2dbcd5fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33b4aa9ce670bf31a00a4e81ff98c2a648f43d2c291f89889e56eb390d0a2cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16014afcbefd8d9cbe8de2f5cb6674c4ba557eb6fe5f28308560864a945ec17c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `032022008eb8a09693bcf1f2f6f80235ccbf8ff5e391b89391be4d66f558bea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1c57cea08648371dd87121f492e8eae2d13e1106ad0f90df7e3c9617b7a32c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a7216be1849f0ff2d12bfb8dc4802328b2ceda2a01c8bfb9a089d27a7996a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aba226a1d67283c9ed8728969e8df4679dd19229cf38b53798c7cd333bca8bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d209041ba7cd9f53185bb7a067e8626b67128446d3962ee1ea822e4ef7b0448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9875f686689171a96959d2bb0b26c52b1305a0d7bcd52db292e4a13eba82c604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a125e6e0c8849477ac2907efb14a0b8ffe6e7071011a3fde0574e06a4d86e2cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b9f0049aae92dca53b61da8e29c65932502bcb5fb064a290f07404360efe33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e22d52a7af7c4b59b9e4e8cb858ae1d0e9209ab617a33218957c58c3a53b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8d486de2a5c8e977399a3beaee9534df07879d435451f3dfa64cf7ebaa8159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d36b6bdc275685507100311a2a9dddd33364317820e15f21c935afca463c56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50234a19dcff9ef6cf68a10e787664bd50b0a20aacc63d7946ce6addb29c9cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675878e098868c1e28bea8cd2b3ea1c4637f04ce068a1abc19c8f162dbaec0b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923887b89b8bf9beff04bddf80c19c2782eb4b1b51733af7e20d6f165a4902a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ceb987af9b17d2cfaf0f279724aa18b973b238a8ec706d63bb03a962ec34cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ac48f0e2f1263b8bbf5b2ca89c8d091eca81c3bfc79d382e8fa1da5cf4995f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fef697f09effc83439511457b44618c355a31cd8df6b224c1da68ea1005338a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be1343271869725ceda5cc3bbb87d56e5c6eca60028bf2173543d32427eb13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5fa7ee0515cc626e505e9be7d96400cfa6426f754d600123a64bfce8c735f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa76c66d800ddab1604b30743dd11adbbdbd9d3e26167eb553568a308dca4ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2973dd53bfe3bb1a534bd9a6842f10c972fae2e8024ca409a6eaa8052d0fa126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c3af7745386ea7f710c0a3d4e29940d5e65ff8ff8e5fc2b7ca57ff35e749ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5b442ca7f6a76b9a3b9bcee6a544752b2bfdc3811be25adeae3a38f9e4fe5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a900a4c57da55a64cf9d6ea91351b0f95580098a4cd6dd1c55de20e0f921c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9399d4982838cebebeb3c9fb1ea430b738efaa2d99f53c0b8f8b445d3e0298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12ea9dd8af079946f8994831cc2ed998ac48ce2caf3df2c4aacffbe442f8d4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b971d633e163ff15807b0efa456389d604315f6a27ee2503624ef4deac8651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebacceb6948dd4df61bb5b8bc0f2c620b723e62a3eb8afc1d99cf5981d094803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8164202c4c2b2f8fe4a03ad98e8bdcf65624ba85f17a512409a3ea268a3cf7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ceb29de439f0e0904e7cc3e99e4ede9a839a6c9aa1ebed5f63be0597e22db47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104bfbd1b74882946ac02845aa3bfc3533ca9ed4a596658a0a167b859a52ed14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7e01eace4f3635093f7cc22acfcb39752a826d89e953dc0b4b708ee274d465e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c784b8f0bccd2fecf27afd089edf37f351bf2e42fcc8628d3a6f09f90c23ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c5873dd86928f10d56dda9eda270a46069c765bf11eac6c66c1dca9bd800d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7727a234d90ac9d178ae18bdcc734bc74a037371675199d0cdee76b614a37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcaaacdf6f6d9fbd9f2be9a56fb8008de74ae63fbfda2e469da5f3327898dad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af40b631bf7a62e78f41fac1244fe89e7b840ee2fe4e265b23e005f73e5df62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa3448c440d1609b40b1f782462235e386c67967b7e14e7500887810593c55b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b26dfab715049431faeabe58ead76e7024ae2dd02e2f233dae697c66a984829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb081219ca284becf9b4414f30764c9c842cf08c442f3c77eaf1976a6c24d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee2f8456d10fa741cd4c6225c6ecccacc0ec014f1d58723588ce1d525eb1d28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18930a82c11e61a21a29a6920499f4280d26d2a09843bdb497e56230c4f05930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5646d493bd6f629628921595d8e9ce8baf205e50738a09eb5bf72262bbd9eccc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02602e2f0bd6454d85b8508c69d6e42238bde40f98400ddb935705fcb786d16a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e328b0eb2f1882f02d9f5c94769c4223fb18db3ee9885b0fff3c7bb1eda5fa6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4242ef019c1588c65da847c1ed6500f6ec78f29c767d57983e7d1338ed612d76`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a98fa618e89a353a83976cd7f6c2a5835082f00d5de369f5c1db03d234c8a9b1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7f477cabdb64886d977d595b547ba77af0ef069bb287d22f7a597e10d25b4ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `beda22474ce7593731ce45969ac785a3352ee925bcb67683163248d7a7d06034`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5614c7f2275ba42054779855a40dd711e1b291df7f626a7fbe8c01442bb952fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c942657de67eec9ba941f42dad87165391f93e904073bd1587419c709f23a36d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49567b5b70fb81ded02d901a56d7633142c1cc39ff1822cc094d6bf4646bd065`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7db2a65bd60e07a0267a834e34157100340d101d9f77d3d310a065e81ed7c65f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d70ae2ab9c8d9046e6ad16bc370aa75734cc78a96d4ba2a415248b86fe2f66d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b13d2d51c200a2a8e7d0f40b9b3dace941ef5133d18e20b8038c6622acbc56fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ec9485135a06557168c6b01e859fdf25a1e2f248c3cffee7f9007d1a93b5c73`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbe583ae524b3953ca8b7129ab2c21af6749ce7f17bc4c546186a367b017b101`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95290af187bb0df513dc54a8c32028e7700acd6872e4cd059aa687b77d243813`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0add28fd6b7a9753672d63c2b932dddfa3f0725edebcd75707bb621d53d2156`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f4ae895d835b5d2a37e95417bb64db2d680bf0a6f15c4eb3ccf8a49a3745dd3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22e7ecd8de969981c099c4d170c25daabc8b5a1dc1fe77f436f4bcb0b2ab7d12`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42c8f69299892c5b8293bf85b9c10be4908a9190992dca7f9e5e2b4745bccf50`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca05fc370cfbf1d414c518667f566299361411a5993963cf1c8b65cf20f28e1f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98180859bc3bcbfefdf0d6ed84ffa32862b8e8fe72b89eb8de72acc58d63f07a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fdab8de368917a8e54bcc01bc4f38079d71365f5a7acc730b3aed5bab5362bf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c88f9b4431e6a8a7772d136ee188cea3686fc58e71fad28d42f46849eb988641`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7eb3c42a888341aaea4070f48d1bbcd53c0ed7a703b40142d5a8507a36df86f9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92db83544a9061f76e29d2c1d9854c62923e0e887381bd78945e8ad72ea723f9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `264a959104ea74e5a3fd3fc32d2f6ab182c9dc91877957661995169fb1201fff`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7122bc6a541f46c93d63e7a1b81a740cb1c5ec70e84777e4d295021cd13bd74f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5779b648170ccf39f30b2d74108635c86365dbe0645ca2cb9e28c6227c58d95b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a94e0358cb486733592becca0780ac368aa1d14d6a875599b007a2dda3af846b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3206716471cd38b0622701da29a0298d700af13a305c864e5345664f8e055087`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebe9c2ae746e7495739c042f751dbbb9611f940d09dc0953bf9ee2bd580386b9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `099231de71afe4cacd2c234a24bd730cfc7aea528de3077b4f670d939836fc7f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a24dfae47f6e419dde22cba1e3981423c5961f34c929b945712f951f88970471`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cb2ac8ecad584f6deb02dd697d5e1c8328dd0196f4179292b7ff1e8d98853a16`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `701af8bd58ed4b97852c07dbbfe88537041d34589490e81e06bb2b279f1336d9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `91f0137dbdb41e239ee7a8084fb3459ee10d2236587e44fc54261d4c2ffcdf98`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9854d97e466f5a17947b8113ac9ac2c0010941b9856b845cc3e1326763a9486a`.

Go masks the signed count after converting it to uint. For width 32, the low bits of that conversion give the Euclidean remainder, even for negative counts and MinInt. The source combines a truncated left shift and a right shift supplying the wrapped bits. Lean proves the exact source position of each output bit. A zero residue leaves the input unchanged. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L204-L211) · [Lean model](../../../../lean/GoLean/Math/Bits/Rotation.lean)

Go 1.27.0 and Lean agreed on 828 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The oracle places individual input bits at their rotated positions. The second profile disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/rotateleft32/check.go)

Go passed nine independent fixtures for this width in both profiles. Replacing rotation with a shift failed three cases. Rotating in the opposite direction failed four, and taking the magnitude of a negative count failed two. The fixtures include both signed int extrema and multiples of the width. [Reviewer control](controls/RotateLeft/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/RotateLeft/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/RotateLeft/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
