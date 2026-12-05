# Independent review of `math/bits.Add64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the widened unsigned sum from the result word and carry. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `64a44294403afb809422b96527d1d280b07ded22c86c5ae97346fcdddfcf5bca`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/add64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `5b307dbc6a0f177ce58576600586f389fde9785ba295b471c09788899cc62113`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `79ca36aa5b9e5c6ac9424874bfe90710839ffbf16a26188fe3d6130a562141ef`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `76e11699ba62393fc1d156a4da53ebf2d208d5e702b17e190376b00f5dc50865`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `912b64e0e164b00ec3d7ed011f89781e48404c22633f090bc91d752b1a80b32c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `e58bbc9db06e65fe4a670265586b18a1645a6e61f729d78c2333b135dc5a0903`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `40406d41cd6af2eca65740d98022680dc6a066d3d9de8df2b0a279dee2be1e02`.

## Independent review, 2026-11-28

Go wraps the sum and derives the carry from the top bits. With either two set top bits or one set top bit and a carry from below, overflow occurs. In the latter case the wrapped sum clears that top bit. The Lean widened sum checks the equivalent overflow threshold. The Lean Boolean matches Go's required zero-or-one carry. The theorem reconstructs the exact sum, and the independent big-integer oracle compares both unique radix components.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input carry failed three, and using only both high bits for carry-out failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `7b0c13aa3e72e7b154b2c09934203869975a5366ae7df9475dd9676713165350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db8714e1d8712442bf073289a55d08f49235b3b6d7932a45e2b43ae068975ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5d11ee00d18d53a2e3e189d13bee6f507b2feb0b80d1b41a9558a84bd2d0bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c0f6e8abe99c9e0b8cfc86bf64fb5985a1f9107df9feaa0b920e636a465bd9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449f9865bb3ec7e215b229c2ef57fa1b556777c064b18462a1229c1751e4423f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `646e58f3dc34713d7afb6243e01c893d6e2ddc8c1d890ca6be5c5462c26463ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b63a8aa393228a34188c1b0b3636f1e0d028d9941a76bc4dd7e663d21986673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `773585bd1d736850cad37e6af85632e0dff99cfd1cb044a32ab08a4fa320b0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93454b7f8fe4ae94a8690ae77031ef12c6e23467c4691b56bc97056cab81add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced782176f3e43346f6f1dac26a27e643066ee6a035800ba9198d7b432c9c215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8b548a876236023d071a058386c8ce4d0285edd648b5f726187078a0177c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7d75fcb3bc634dd66c307a82a48a09ea92ea548442c99ec6327da3ee0ffc9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b9a9fac94ab7a38aee81d7e634d69bdd443d28ba0cebef88d8fa89dbdd5077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ca40ac428673aba8bbd0ff6616702f5c6036f52e8064b87fa9fbf8617f8adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a94473d8ff54aa4813c17638e292c4bf55f2ce0a07937c5f2fa996f29d5192c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a461958e4341afa47e491476f00f3161431079c71cb4383549a8735e1fbf309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a337389d02787e1a8bf7da20e537dfb41de8fbef8e7fbe89870e813b768e1e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb5c15f3f79741e9c3f2e923b9ba4028bca358466bb111f0c3dc30b9da1f2e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcbbcd73f9545d3d2baead09270d1e0db806323aecfec8ea2f84106e2636418a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd0baeff84db70bd92fdbf9f872fb00580ff661b694752493114c6e5e695f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8890b80e26b2408ff4095f1a56807f7dbade59ca0946fa008b8cfb629d4801c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4a8d07fd96d2df629cd1c38ba45ea0d10d35c4bf70e8c3b33c59f5adfafc1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23cd85f6004e65692937eb5827ff02d8fd2bc086fcaae1850d62e8f694a5e4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39eabe83f1f9f53f93a58f776264da917e0060abf2c5a95717f8db9cb952c4fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7741a92c29296518ab21929efb6ae207cb9476102382fd589b46808ec751a02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abbe81cfb6bff7c410296f156602e9aeabaa5837c9b079de96074c48f4cd2262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9c5fbb08ea36dd0e4c858713034ea53aba2662a2724a718208bdf96bef4001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1efce41e35cefa79a25f9e86ad2510e7c7bd8f81d03bda0d496d5131496b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c12311c7002b4ef3bd6ae041da2269f1b34cea7d822400b6ae976eea5ef9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f4638fc6407a13880d90cfaa2724d77bf24c7d61b251354748e5beb51ac5e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd1ddc4cbc48df9b57cb664afbab54b4bf80f11337022ecf460f27ba0687a953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e87d7cc5363fbe4a957885931b30fb050ed3671b066fcc558501c7861b7d862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f080c7db1af8ce43d56f9f49b06dbf76ceb1bae097aefcd132dbe564066564d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e303b83db537a18bf47e498969fa1ed0afe302b50b564b5c11fe1257e8b6d1b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `036ecf43e51d45a2a4becd6e764baa7302ce1fc2317a2fa94ac48a5cb5d98586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73c374d35e935305001390f1bf2fb1a8fb6c6b938b1fd53b61253309e4b84ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd618b34d69b8f9ecb34f67de65e878b9b70b47f0b343b0b100524d791bcf89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e9fc47e23b809bd3c3b95216d7a904139d4d610ea204fab39c40eb4ff0778a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f906be9bb51c4a8e2331068cbf2df6240465cd0d6d9f118ac0bbbc9bb598362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b318a7928a2cc2c33ce689665575039fff9b8afe8095c9704067c299c6ae73d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6fd6d804d4050e7256eb50b765f97279752fb771f12f09dd656407c4fa5707e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c57a9c6418c31d28184007c1be66ea560fc55a40df901417b8fd07dba54cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `040919e38665be7eaea653b8af88232787d430332d05edfa6b2748e3df472c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ee43dff9507f376aab245ff5d1dcfcd013b3c90591206c864dc29161765a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30804c1c7d448e6087382367f80fdd2385008666af1b78abe836fce5bef483f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f50d824aa5bd9625372468b944f92e8c3700d20bc60c36263e45b8be144da0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2859649462a22286758e12b9f4a108bc97d8dc54e4348eaea6e25712ca09cab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0f9da75186667d3162791fb3b6052b21dc023272faa85005cb2e8dcf344337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `775eaf79371d11312bf847d038eecbbe7471af6113ac7f3464f724d8bde26670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d82e5937153f3f3090ff66454e96bf43a8727444e90a7492dc07a862cf1134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c873c8814d3268b810cc8f0701ba4232e8958bdb6efa95f3d78b8e0a7b0740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74388780e13211f90344e2e0772de2fc6db14ff75ff53c87dcda6686b55efef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e7c7d333f5d1e87c4f5def28dc315e6a5d358f6b62e6dbb1904aa53d94ef40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd710d9cd8a30501448d9f3892fa1a1d6c22525c7f8eca168d06ba352de8fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d410eec11d00da7b969f366d1aa90e49cbb91195b71be227afec365bc3f377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2972d8a0cd76fa24e999e6ed18a898ac65b47c10773fd9f5a05fce22a57ec382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5d33a85f614a13828c3226a40ed3071994af7752894961bc6de112c14bbdccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0046fb20ac2505765209c1cb23b77606ac8c03156c2222dbc19c7ea05f4524e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc3a7559d1f40178cf7faee2d99956ec7b37435d9481b610de9c3134b362e8bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5550ad50c41f79f641d8f87ab8a662ef32093044eea1abec94e96f73c006a251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db57af0ab347663a58b425b83439218b8a941faca1ab455753acff2a8ec52a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3045bdca89852fa5bd94c66aee36e8fbd1f4ca9ce66c83e4de9f1d2ec94605a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fc0ffd73cebb77195966ceeec91cb99ebe17f1f695d7590d956da615a2a6bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ffac5250ab0d05614d0a789fb3f28c73a043cb8c5fe52df7e68019a9f8fc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a310afb7295cb3398c1fcdf0d1c520829d82fcb4de5dfe838112796f96f6bfb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bcac10bf8c6bda7b2ed67ed27a13d0a369d667f2c26eeedb2a48dbe00d2b865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08abe0a05fa4fa1fa8bd4af7011e88253a61183b5bbf24531251ff397c7c5ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e538111b6ef440a3b84a34804af6804cf9ad2196d2a0c83f77094bd26d24706a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `732b587c05e222433c504e5163e4cdb6d178fc31c7dbc491f5737785e46f4c6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638601ce8bb9800c4721f3b3ba46d45493c1cfef8ce043956955fc7806bc8ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a766b92a64126cdbaa269ee5847a2f9d301cf6d75baceeef57a43f5967270d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80be5ae591f93c4b802f0f4ca118a8d7640828bc4630bad140c0c74a5d56a853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `affe72a4a4ef66a64cd84eeb11eed40ecdf2d6df42e4821eb37e2c3ba82ce5ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c5efaf9cf9d29a5ff4dd81e7e1ca5b4361a43b22450bca544d147d3c9a1ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3ae6beeb8e9dbd0d77cf46a9d6d22f98be7b33849890ddbd7318bdad86ada6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9bbe499fd9a3343e15d99d579bf6012002911a37dcad6c5bd2dc962ce1a0c49`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d3b989a6a51f5df961a96668338d0cd70be92903fecc8942f80c89d4a55bcaa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `581ef386c93507a6f6b9d23ff518886fb11b33bfe57ae1ac0fdb59881b2fa6d1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `264eed7d27b8c3b7c25f2f410eee6a17b344a87f015bfeb240c397891d5556b0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a57d04f9cb775ab039e9efefa717c27f768e2ed82d55aeeffe0787e92935691`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8412f66bb325ae3600c1a5760e8dbb2af3cdc1344b68e8587a7c3cf1c2923c5f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0611a258b333857f52705e84988d7123aac7cd666e020adc540e0ef1bcc5ced`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ece199432d09a21255899c42846ac246692f2e65cda3c3443c0f58084319a9d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e029a4a8f22a85a47ba36bd5b20406d665fe72d98845c6683755a243f462f15`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db3108f23b32fa1d52cd3388d7e49bef73e8ee47d6c30e66e086499f5cde3f3a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a05fd1e4d5a1a57f8b97220f6e1d701149350e716c60b41959265ee47b7ef408`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69817cbcb209d8ffadeac3892d04ab5966e314894106833fa01e93ce1797eaa4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d82ac6414c7b0b8adca94e2ba4eecdab388df59f2fadb046c7da695942d45c41`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e8daf879c280389ef30a3ea7b99316bc5695d51a56f8a85dbe81b3d7cf4d9de`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `567987ee71cde17fc4d00782d3bbe8e9cb16c987d0705ad7e423cf24e7987db5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9a3711ef0dc27f60e4d10b9833145f9fd355259ce811fe70b5a4d0fe59ac533`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c67c62780cedf3f71d18dccae252ccdd276dbb91c88288cee0e90b65687980d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b1c21caa9a2770fa9985e8f5b8f758f1080be5fac9ff91c428a3e2ba272b4a9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3aa2a5e25d2e97c67e905dbc37950c9ddd597d39ff2e83fefc695e9186eecd5b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `623891d0f2d9120f3e8d8c409148eda899569aff43d3edf9d1c25ceb467344e7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `260952709757e6e09301eda8492bb57dd064da171ca5ed016bb8435d3dad4857`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3a0efc19b7a8301d402a0ed43e0931e5081c41e3d6efc1093934bc122131bd3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d25f8c75b337edab1a8a37f0715611ca7b840e3a7884d52d140c3cf30e1f6139`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3db21beebbcf4884ce28462f072f9570e8a48f2a7d271f6f013a2c1e03af69c8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b5f49ef4bae496471baaa6421622f43c54b486a9a4c0e7b8c5f70635026236f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9cb420877cafe8f5729bea570e4a5a86234de99450a2078579268a42d85bbbd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `845dd9658e6ed0842b408e1b597e994f09f91f710459763f9d5b262ff500e96a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e529c82f9d49e208395155f99725e4cce669acdd56166a728e45f10c93413923`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a8664855601fe6ddeff00d3619a6e1cbf53ace0bcd88fab2a989b7bbcfce2a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fb26967838eea1cd5478add25c96d4d70528e63d7693279e7b8e4feefdbc124`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4dafe02563fc612ff75f00d61ee5ad93ca00e7f7011a1fda6dd21d3c58b49948`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7622fa1baa575b839d9a6ddaa1124cfc3ec5fd16308d12e23a811d3b3abe963d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6521cb48ceefeaa2777a428738265a8b6c213e83630d2132d9b65518bccccf81`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `796b1674517ea1be825006d47dc570ccff15dcd17743e7cad7f6e37997d40fa3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `52f9276ec19b783eff387ac2fe7ccb411b506c84b4b475ec0bb3adda774a963d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e7b7e71a4ce4d854ef9203a3b0ad853c484d3a5136f65518a86f162fd6ad430e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f48daa59ac7b0112fcbba1cca005124d4de6788bb8381a8f36eb1d282718b296`.

Go computes the low word in uint64 and derives carry from the operand and result bits. Lean proves that the low word plus the radix multiplied by the output carry equals the exact sum, including the input carry. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input carry is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L381-L393) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/add64/check.go)

Go passed eight independent fixtures per profile. Dropping carry-in failed three fixtures per profile. A carry computation based only on both operand high bits failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
