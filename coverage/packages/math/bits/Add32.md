# Independent review of `math/bits.Add32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the widened unsigned sum from the result word and carry. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `7cb834c0832207df293212dbf8fa2977edc1ea8c82a2338e148908df8f24d0c3`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/add32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `0719d39e8aa1e807504a0cc2b0460a4df6ec2f7f5bb14d8e41e7b13699f08bb4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6c8ba95add893c3bb7206a338a4c9af700fab28c96983499d543e2a6779665d6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `669087c13864200bca8f1f82b61cf7c3bc9eb8f4e6f5f222c373301402348e40`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d2e96b85ac76ae02b653140daee268d7264bd2b9fb3ce4df750c998f41cfe70c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `394e101d6235eea1e905234e9a442e8c4eb0245fef173db7a1bc685e0139ff30`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `d117d833e18aa7594ee69b32140ef85984272aa67feaa2e6f30523322d87d3dc`.

## Independent review, 2026-11-28

Go widens both words and the Boolean-valued carry to uint64. The exact sum is below 2^33. Truncation yields the remainder modulo 2^32 and the right shift yields the carry. Lean implements this same split. The Lean Boolean matches Go's required zero-or-one carry. The theorem reconstructs the exact sum, and the independent big-integer oracle compares both unique radix components.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input carry failed three, and using only both high bits for carry-out failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `19f7e9f6ce5e235712d4871b7babf30958a11fe23d9901a4cd80cc5a444a2917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c51b24545d4360b892e5440a81cb7df1e432a982d97ccb62833c1b7385b43be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccfb936b7c283d4cb56ea5102e8ad4dc415c9323811b4246a1d7b935c26a5646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4968b25ec48cd3e5db9cb41eb1655f8889d8919e38b55946620de8722192e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e43b76ed5f9cde73c96587ead3d016536da63047d603497cf1b7c5ce0ed27c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85901dcc47041570fb7b28dc6cad3a3709bc449c2addb90a424d43b57dae73e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6d00fb7ce214935c870afb0ad6d2856aedfcb9ecfc564f88b5875c66abdc1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9165f4d980812a277e9ef9bbe8a2bfe16db3dd40751911e4ece51a93a3ad7da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25d573499b35f51c32a5b3fd55704026a50ccb875359164d83b338e4cd3ddc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6907a9475601294f109df755a7a5c496956c007ff2e5e0ad4a81203399b4b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d401f7c2abcd010e25a49dd2212256bfd314df3ec001c14f655be1604dfc01de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f75bd7cdbba022f4e051f65c5d80f9d09f33cbf5dc6a4df5d46c93e72ba8d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc6d02e9b5b86aba4683e990d624aefd5fd756f39c6f57ac34bbfc7878b069d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b1fb21de4cae3b4d63ca17ebd05d6cca39c8c95bcaa9bd845e92ff44f5e23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2761525722931dfbc150af7206f80caa6da692de1906e3be5d6a5608fbfc89f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8838c928addd2bf8ceeee390c85dc02ff02d7c8be3ea512ab23be3dceec0fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f6642f2ff42ffa5f0841c54701c2c7f1181955dc9adcd8718a1ed1cf14b5ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `668260da1472b6af6335d58c224e8e4683ec7ba10732dd8b93e953f814ba4c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc46699adf91a5246515ac386560c29be62cf5c561349a7f21c0d27e286fb401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448cd447ab8d58e25f31937db8da383cf2f93d08f8318f51432910f0bd8148b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5f1b119c2c1c6ceff1054e7a66356597631f28aabd01f85c552152db73fa29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed98570ffd6dd2be405e9d42b0cf2913ee2f8b82ccfdd82707bd918b1b57871e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c70e3fbf8a6d6bd8a8093d6ac97f7edae3f684db6d72dabd178e85779fb236b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc9067ac83afaf93ad042593bb5c853de75e87b4578d982d19b0e6e9559973de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd67c0a778677f2b9bf05519af68b3b5fc599ad0035209f06cedf2442273a15c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93e1b0d0945461bef2708eafb742568a0c4fe4ae9febc2926a741522f86dd3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82a72e60e56be56d626b4d8c63a328c7a8a0a30389401b05f80961bbc97e7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba7c4cd96bb573a24b85cf2b35cb9494d738620dc5975efca2afdc1792d3c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc036a10c2afd564ebed73917992bc71b5998fec577bb60dfedc04da6c183d7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83177f7d68c2f9277a255b303c84d2214af38a5030aa773b7bc6502f3a6e172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2891d79a043aad0652e2a8cc3c8bc2145576681ea6207aab2409eff1847108c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa06d0ba78985a5973f7c274ab42a757493b518e1239cabd2a9e863bff87185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc52a9140adcc3f8da5f55bd74b3d29109a3a0ce0805075d420164ef185954e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8148f0b5bd8d595780b9a24e7bb51cd69b5db5e1e8c2bb41669d9e60e4d3500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e7b1fe3b50cb13c66fdf4153b23b8be6f9734293fa4b4e19113751dfe124af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28a78d29792fa6776fab01e9b7c66b1b968e2f6a3256f5ef32cadd051925799d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2705c26d4ad18c67f3e874688b7ba241bec2deee9ee5a8119c7fc479e9c2ee16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3578cc98825b4b478790f9e445b505dfca1b65497d8fba89e5e2bf0f4a8fbccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4625dadf71de3c4b309a044e25492b3ab289cbcc1cf9611959ec0cb9e5c2f17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48afbc08897af40cdf2ce4cb0aae35d2ce64c0f3986bcb66adb9ff9657395f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87292896edaa403590bf2046c265225a599b0b39d6a671596bbe5c23ae52ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706c349772d903871192d1d4620aff82b87cdf403b6d00358b8c433e64326f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff643841bbf7f27951f89722843ffa6972337d9bf839d92d6a017f308dbc3083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8583aeeb6ce842c33a47dca6b9f816c3592c00f40f1b5fde3a8bf1f23c2c3ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d7378dc777ef12933b6c94acb2aa80aedccbbfd7ed4e8726465e6bda644f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb300f13bb0610cae321f625dbc7ba1e4be90755d1e1a07386d394fb91228782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d82dfdf10f321649a718a1ef9381460abd348274e55ffc576779d121d6bd693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbfe74227568efcbd479565ec5c3ee4bda445f1a94edd55250cf6657f78cb04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac222ac55ac3c9e854887e5b5bb1c20dd51d5edc0e8b91fbe009a7b1b503471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feeeb0701f527cd21211a47d0fd1a5db36184a18da00cf9817a0a26ef3084e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2d92c909d81660dcf9fd5c656c100a92c4c166f52f923e28bf368fe542c00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380fb9e70b6a6a467015eb15931ca798c61c9a402640bfb61a523a998dbeaf4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2532f801673ef791f69fa404ed688cda5d8040243c24f4be9e8ff6539c588d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf9c09c43eb7889c24a15519347f324ad86de040afad82b4fd2141765013390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7d3773c4a14acfd2ba3129d12b861cbaa21b6e298529ca6ee46c638e16bf36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54240521fbd3b353fa7038d68b81a5fcb9e746abcd0511831a3aefe51b6b81eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1710c580c412f9b65aa08f275ef28812e6e9a2af4fa865ce95e4be65fd0e96b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8e7b38d58314b704b83747ca7a070a8d1d3b8b2e505c2709710b47f37a023b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22be46b343a3c1b4b46a7cd4623e4fea28e8acc83d9b7e3a213a07943818dc22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055dbc27161a254523193705fb3cf664f2f8983a9b1d380674799e4820a6e559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a8cab9b78f70f268048813d3e0bc5be20cac07e21e3c56f197607e56a2b6fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f873ec661783d5ab81383984625967b6d16cbc310caf99e3c9cefe27a784e271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec84ecdcbc50fc1ddf780c1d5b7f8d1df129ce976bcd43acba92474c735206f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf7763cc5b975f8e86c22ddded55e724e41bc36ecc1381863b6fe81707edf99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41cac6ac014b6f43e736d8cc57f2c05ff12b2cb6f006a673319b60df1dd9362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c17409fd98badc248b625cad7e0db0acf3690ca789b0082a56577dc9758b37b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd8dbed4c449f7959d16645cf6575b8ea466728af0dc524bd2c2bc921fe4ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb4074bc4586f52bdb85817fba9660bec56c2bfae2e2d179ebe9e6d5a2cb6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3953564fa0bbd668e8bce4d48eadb948c2a8ca82ae745ecfb7d89acbd5cb69b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `728e19015a571834dedcce34d7b9f2e79497112f6e0e6f914e129d6451d49a1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10a58b0c01d37f89affc115fbfd64985df2e821d12eb0b26dceb7fd9995e54f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7490bf338fbba0347a402f5d547d152ffabfe7651faffcfa4b474474ad058420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7aa2f2287ebbaa6925c8660b8c73d1ff7f6d6948f0285ae44633211fb4baf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f7f30200b7cb4e47f86d880292fe52d89e36f022daed53454f6f4715b3810b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ae2c76689fa7b211b803df166129211ebd122a2b2c59b84a6311fb35d9898a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2998e8f68ce3bd96e167a4c7e1b7274bc5bb0025a9c4a73159de83deff12c851`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09a59f30c8f199d89b33c19432f71e089dea9e68ded019620b5e6d81b7d27240`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04d91edf3d10c40437b234dec19e2202a88a86903e7dc85b5959052902cc67e1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0437107aa76757750c390cc593e05dab13b9715f37415a925d2b2e8b65c6c530`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbd1568d4d9f838bc4f9973aac20c760e91611db8b1ac6d30452f6fbb3a130cb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bc674051b0d87c8c297402fc99d708a5cb82423494c199d2ae4cb9a3ce65c0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69cfca2e9966cb59e488f9af0e332a8b455b665ba0c77c226e7044adb6d0a83d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `edbbbae11d05d11902fa1894b1a73b905807d7ca981c9f2af36d67e2f469870a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66900970ee9664760b699123ea0c93aea1c5a94360a17dc8cbf85064845fc8f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6be0ca34ff3e3469b5718662ae15fb580936a533f195406c2ad3680f1aa917b8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa996b49c165ab3640bf3c66c8c01b47e1d8b1932697f666dd9c0a7892464830`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3258bf24dbb55dedfe73e04b9c7eda92119d73026d7080111717c6ff31e38de`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8696904b93dcda9c5c73db522047218d4adce949bbbab3b7b088ba68a660daf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `103d944347833871287d3d89e11128a0f64c396a1e5145b5dff3677fdece89fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `486dc547aa38a5f8c171c04c9d6fbf0169566839b5c5ab26996e551d1e183934`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `410c48fb58f106f955a21ec4c0f8c2f1c5060073e5adcddd4c78f835e248e59d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dffbb580d1b8e67a865c12a7d1896b1c64ece13fb74eae6f42c1c6e23525c5dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a73340baa8cf71c4bd8a5fbf2aac2e013552ee9c723e255ad994e0f712e4b642`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e59e0ef771a7d18e06e0024fe9624d56fc427bf7ad9a5a45f3285d89f384ae4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f7a06da400b7e844389ae822412dc638a0c4d145b64a5605d85e23aad32a507`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f06fdebb0e6019ff1da90311cfe425aeb8a5da265e288d3fde5e85b7cac366c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f754abfcc3dabfb9bcd66801a078e35834f8c40210894130f2a053989da9867c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3b040b19b3c05900030271ceb43b372dcfd4e2a8e804a29af33f71b2c9b8494`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ac81ecd8dfc25988507b99a4746afae70b4d91cf6a858480079d791ed6b3623`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75c5d7633409508b40a9c8e54525e122f24de7d2a634f00ea8c806a89c159f22`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de7b3ed784c72c7bc7e1673dbcf8b522b57c772a2ff5c244fb4c937daa5dd319`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfd64d9c54c417c9f4082238b08e4a8c850189591a99927ce56ef76e36198271`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7963bce9f2ca7b724f46a38a8c3aebaca4ad9c5b6631d01bc9fde9ad9e7b7d61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50fa77a3e223f6fa552c12cf49ff3d7def95ac570549a768966a3f27fb6fc0b2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e2dc62fec00602c96658dade1756c2d582e932aceeea45ee36e735928789055`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4efb913bd6b5f872ed81c677d175a8b0a72f9292b6d95f5b3be2dcacd585995a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0e225ef35b31d6a8158114fe6110ded4c303d70076defc5d0543c3c98f0c004`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `374eb4b9640a801df2e983b35400515d58ceb2c650bbd75fb7cd3752b617ea7c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64d8c93e3756075d569b0b13fd682076e5a48565ed4f03292b3b8b7b2a6bf005`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `14f9a50a37cd7e4afcb85eee42c626950f5ffe32368048f6fe3c6b48ef6f517a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3002c6658dbec0419d72d52456d312244c2dddf3ae94e325960f937a90eb932b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fb7b67bd9fb7ef97b50500ce7bfb7de35f53598b3fe8df7864b3faf5f0a7ae16`.

Go widens the operands to uint64 and splits the resulting sum into a low word and carry. Lean proves that the low word plus the radix multiplied by the output carry equals the exact sum, including the input carry. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input carry is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L369-L379) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/add32/check.go)

Go passed eight independent fixtures per profile. Dropping carry-in failed three fixtures per profile. A carry computation based only on both operand high bits failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
