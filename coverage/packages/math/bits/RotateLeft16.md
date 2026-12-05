# Independent review of `math/bits.RotateLeft16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps positions using the signed count modulo the bit width. The native control distinguishes direction, logical shifts and reduction errors. An extra Go-only reference checked all 65,536 inputs across 24 signed counts including all rotation residues and native signed extrema. All 1,572,864 agreed. Reversing the rotation direction differed on 1,244,544.

Evidence SHA-256: `16b671be158f316ed6b81bad855baacba9f1e5e6dacdbf6d11a7809be9c0afe4`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rotation.lean) · [Comparison](../../../../difftest/math/bits/rotateleft16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `388f9cee2084cffe75a76d6c918a2024c24f3b72ea7f772bb45a0521518bdfa8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e9465f1cbc8dddc3417939bfcf57acb2a1798aac040e9c37e989d44a0d1397a5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `62258a46a39e38419bd8be598b4f5129477e4c0c18e926d9b11f3846bec2139b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `90f70b370cb82c704f47c27379be738f0866ea4ad4af16abdef878007c9d6573`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `fb28302698c976fa60dce2fba8c3cdbb3ae30033e549b1c9772e96f34b9270c1`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `5afc9224a2307e984c5226c685163501e7e0bd0638db91babb67b65e570199ca`.

## Independent review, 2026-11-28

The pinned Go source masks the unsigned representation of the signed count with 15, then ORs complementary shifts at width 16. Masking keeps the low bits, which equals Euclidean remainder modulo 16 even for negative counts and MinInt. Lean uses that remainder and the same complementary shifts. When the residue is zero the whole-width right shift contributes zero. The theorem fixes every output bit from its original position, and the independent Go oracle places each input bit at its rotated position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 444 boundary pairs and 60,000 seeded pairs, with 20,000 each from seeds 17, 2718 and 65537. The control exercised nine fixtures, including negative counts and integer extrema. Go passed all nine. The shift-without-wrap mutant failed three, the opposite rotation failed four and the magnitude-of-negative-count mutant failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `da93564ab5aaac568ebcd996f2966cd4071dc02fe0b9366dfca3c527bd1020ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207bcd1159a1344e4e64d7f13e95eb20333fa6fe331f0c43b64ce236ba445bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d45c3709b47de068c703b13baccfef88e615c9d1d9c74103c148c260faaa4d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cc17f4c61bacb5d214c1d4a78b3dca39c6bde4fa461530787c2350500865f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0486365872cc235cad9956e0435b0ddada251297da9fe99dc4ee26e2cc059e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e1678f7713dc6ac5f5672ec2fcdcd3ba8ba88bafaf79ed6b453e284e7bbc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366f76a81715485fa59829d1f4d4fcc083fccd37cd351dddf85b976bec9c11bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab13eb1bb98ef960e88d788a771b066aec6ab8a77eccb5f241aa7b5914a0637e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24063986a40c0a197457a030f3e571e724c1202753822f8aec7e2447c72b209b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524b5ca312c486222614e88c0266fe079955ed43fc4a4c89f40ca69d90f11b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bdec0478b4c52cd86e609f62c6415868b461f47513c534083ac5bf65d7c771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb860d6775f899d81e6f35b0fd0a63c98305bd7fa6d6d58afb66b6b9d8f6c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3150d10f540b83d596668565dff5d889f7056d41b7fc2417e4ea6bfbdb3f9f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fdf879d2442feb1a42671c27af211cd04d73bf124e9a65415676ef04ae83b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20075a572349a81ebdc0477040a5a01fa96a93a2e48a5eec9240c80e42ad4b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4fc58546ea383978d5d878a3fcaf586f9dc06a7fbfa15c3e9e176658dc2bfbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa0b7dd5632dc35ce0faf5066013e7ccef281d914daa14aad19aa94549727f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c8634ee3a1cfeb601e75e9096a2fa20d18c733619d52334a5824063618bc492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29598182c53243f38d7ccc1c197090d9b1994142f74ebd1c51397903b78eb6b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580d9f1b73e1de90f7b6f90ad47855aa1303238102206512c99c0f1419b49817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22670f1b931a81ea053811486d2bb651e3cf493e3445015bbdf1f578e71596e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd84da4c99a24af5ce7a7b6ae303797e2477e29c05f46b6e9a075b54a2c278e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5692befb1038c5d5fb8131de146026a37052bf147968ca545fb882f67c8c2507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a426ec6d60b4269ca8cc719756ae26a1508439f6817ea15f6ef5cd8249a7128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2f7073b227897760a3c7885ec733864948de93dd991e9d516b447cc9f0c79a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b5902111781fc5e7a654585715736914f5deaee80d80fa8100e55c1b011845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e079d748f241a8e2b4d8801c0906c5ebc14898e1b0c0aa32232308cbf442d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf3ddbc705a89ba0be7be0d4cf6c0ec48509690d2e7769186f5cddcbe9dca95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1636e3624cfbe0bb9056201fb82840183bd25f59d9ad933981ed9a7a54f2b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6474c416e690da9390a203d5d351cf60c1957fedeb3b892e01b2430c29b278e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39b13d72116ade978430575c479cd518945c970b7876f56ad9e8cca104d3c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a9848cbf370d9dd42b04f4b9593f519cb7aae8757e6af609726dac8a672dfeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cdfc5f470cde23c8cad32b7c6f1abfe39c67991fa59f6472ae0447519f09bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00e24f883788404a635d3af661e64fd3281a0847fbd7efe131ecdc002dcd9c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f71fded543dbf57c613bc2b41cabab89c36862c44018ad56c228ebc8d4a70be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6882de9497ba14d7d18d1137c8f6716d9bdf105cb2ef828242ddf1f660f83bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1446eb7d36aebb7c945d6f8622e5fdf218dfb93179c71911eb3a8668b7fb3ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b70f32db4aef6c4e7e2359f2804d8028a7c138517df16c9fe8b21de4ee873ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ff0560afb78ba76deba81a4184e7f9db99cc7661150068045f804af912f02a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e9fcfde6f088eb653b642bbe79bbd2117ca9436156da66d7c9e48d9c0e92b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3750ab771283a862c50063fd2fa056c0fdfa02f0458bfd7eb48d1daf1de67208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14cac46fb2d8d94248d31b6b261eaffbb344c877ec7cd6a84a5decdba80364a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210de472a69b05a09402c52c36558d7059cb000a70ce56a806a491a4ad652bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5160ccfa39942ecef03548c5c0bb4c0fddf53440e2971ac410a2c1768e5b67f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9cc09597b4102d906490d1729aacfc2f73d1bbb648a8f22418a9a8ac46dd928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc172f5fe8c4ae6f4e5b9b92df696443be614718acfb58c8d1d3925b7c0ace8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f604dc5ef0912fdf10221c36a815af520110f17e7efc98a6eabd92c74204912e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9cf6885918d684f5eec5852d36ad4c1911225ee66115c673c72b464d60b20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `096f5390709969035724333eb848f1e1acff190a68013c845b60dc5ee7490161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f13a0f6f95beab453a6baeeed12b5ae833264c3e0cd87174be4c957de69e93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13c24ea8a7006b55d8298f9302a525457188a28032c5a0629902a01a51cb7da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5073cf8cd37f9b913aa45d11fdb80b688005be5febd78847ed27a613d8257f31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1e07fe333f6f88380c227b881258f747e2d10c6a889ef7f336a24d146e1df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97bca40d82e85b19c85ef743ba1c474718d17bf7696054849647829949499731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aad9543ec6d21ea943795eb2c2a0a375e59f8baf423b7c83cb71d7d991f16f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf0800e06feec972d28c36ff25a00b80266da60c5de676059956774afd5113e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f58360271712544280e4a0b28043177ffa56ad08fb04d1c92e11bc3f0098d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `442ee8f45a9781ee14b5fab6ac59ab4564aa4e2b1e3fdd5d6d962f6e455b768d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d769c0d9c1fb34f008fec337046b6c27fde58ba772b5a0623da3e4f3a757db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bf83e897c5f4edba8453990590a81609868c3b5d8767f5878f783fc6f237d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce457a2120da0e5791882d38ea96c5a54c434bebeae2d3ab0e1c9d331c4fec6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2afc687327d634e6253cdd5722b5f332267c03c88661393a9ed0171aaf8aefdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f00a516057f01885cba5cd8f4377c930f28860861e6d993dd7713c37cb8def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955a3c2ef61bdd2397a140c0987158369c449ba2814ba02c224f012644fce17d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce701a93ee4a6573afa6e2f8e6e282590ab2025fb18205db922fa915656c8c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd86ce569caebb5ed6707395d5a4df2a229a999dbc861ee1f7d6d8735e009f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca75c68c27ecc1206cabdaf1e041e5c96c09bdf5a18ed447344ab8f1d4cb7fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07149a938dec307f3e9e3b2e3e684b55051e056309b5de42b6c926c4e399bc06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5065636d746c7d58eb224acf7d2424b757aaaccf592e78a2ebfd0cc589206523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30a66458fa38d5429e6eb488dc12d7b0dba3855d76b0268fd8244e524ac0220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c0968e3679b682277e6ad76d0aebc12d07c3fc0556f8d5088f012a70ac39099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d95f2e443864449e09ae05d6c813cb724ca7538f6cbcde852daa948430e75422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d892e7f332f8a61be24ded407de3ba3690b3239dec657dc84b4e56d574796ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f323ea47b9dff6b83d0e1bff729d45c50bd4cf798cec26d5fb96c128be0a6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc6f472e091d0b69425cd6534641351e4b35de64fa7ce1ccc978d83a9d6c18ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de02b5af3cd46867c19b0e8c40a52b611ef626294adbb3ad09fa7a2be16bb731`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `117a26adae3be5a5bf08d53bddab725b13500790a0d05732ebe434184e0484af`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27facc87e617851d68089a976425177f45d575c562b02dc4aaa9cf668e6f2ac9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ebf693be2c532b19a4402c565dc125ecd81f8a7c9a3d68dd666fda3802fa736`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1493d9393b0ec977990afa834794e1478510ac0cb2102f80aaab7ac926273e2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dac6c87a130331bf0c83b3c80e91572c78655147d8fe8a08f03f8541eba6f98`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26071563aadf4e65867698819934b30ba64717cb6d9e13fe2ce535b420b31bfe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9361d6f218ff4cb6e04a691090970d745fbb3459d9a1dfc25e0647390367988a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4652a1a4406aad4cb68fb4f40c04025ecc281425c8ae8e8177b8a792a32f4f53`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83c8c298ee0cc5730ebc427e1343101796ddb9e0473f0810cdd083b21c86069a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17d11db283240092f09bbac835dc79f444bc3fa576f41dd6bb951081ec8ba6e1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6750883b5ab21f5b2bd44c4636961d5e284032810db2efbf1cf5ad82eda416c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42dae34f6f4b42a54cb5886c0fb1e556b62d1bcd5f5389459837197084cf4d3c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f48b646ad16347e78d229cd5fbfa95ceab5e6267f0d9077e35bc9f45071ae3c5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0f024fe4e98a8359900acdb8586a427512704d598b904c83e2b0c908117551b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7850de1b3875cc5da08baba3e93e10d2f586a9b4d21a0ac4abc845fcb12332d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8eccd74a04ba5da3b15a7e5847687fd8a134cccad2d80275751c08f66fad7145`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03be65456b134e23da6d3bbcb3d25c660f557a699229d078f7f99180c65e2e2a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9f10deea698e42798746c2d8c11ca8db35de9beef59e328a32c9dd4b3f4e286`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f0d9b9cbaef7fab15028fcb5246dde9b1c7bb137f63d8d556f81df17bf6ee89`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96dde739fa9c6aa18136e9c82e01cfc4f7f1c1da27b7a4e1454ad8e0d43b1eaf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79bfecc8d35aa88b9beaacbac464c910fb44cef30b01dc34de79e518d842db57`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37c6defe5c4ab7be5aa8acc57def82dda5a9231c9d665d917018178c9fd3fe66`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47d2d5f825e93c176a18f961d81acf3b1f2ff5d556cc1853dc238a1e2125a85a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27ef2cb34797e241ec11f05b182d63537fa38e93def258e21c0ea711a651f2da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e220084ead904fa429b2bd6914ed652598025880ee3b0ebc2819db0b6017e773`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8b11fd6b477e5c12d0c2f7fb2f4815c1166abc050a6e34f4a643c70b4e51d46`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93d2ed9a93d464e3b76e78fdf672e2b89a18ae0204294a154c0648f181aa34e1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2f5a763478d96042d48c993dd4ae6caa7dd0863b9b7621181532f61bc90214c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1e6ae062173ac9cb3edce8afe45843ebecb7d7de2287f1ed72459005619be81`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52e43c95d4b5200d0ffc50301a824f5f26f4e9d01ed76a486d0848440f7b5e82`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa579719d8bdcdd3aff2bd57902770213dc90ac3fb0fab8658798bbb765aeeb8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f795248991409344ea505bdda429662dc07e33fe2a2577afbde6c913c760e8a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57eb014c04252b8918b998506498eee8b6ef13d1bb9805dae93d3bba14690037`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9f3dfc6bcd1923d3533ed232f6b9ba382a6d7f20de78c313921b597028f4ce4b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9c8673828a56dfdcde1381cc1901e104e781a3b93f65c9d14d2835a5b22d6ce1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d0a659c34fdc4ccb5a4ed05a0e9e7593e08184d22e2dba5664869dd2078b9374`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b17daf75b2e1ba7653994a3dd4f63546f4d63df6a945df43c7f9525eaaa64c2c`.

Go masks the signed count after converting it to uint. For width 16, the low bits of that conversion give the Euclidean remainder, even for negative counts and MinInt. The source combines a truncated left shift and a right shift supplying the wrapped bits. Lean proves the exact source position of each output bit. A zero residue leaves the input unchanged. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L194-L201) · [Lean model](../../../../lean/GoLean/Math/Bits/Rotation.lean)

Go 1.27.0 and Lean agreed on 444 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The oracle places individual input bits at their rotated positions. The second profile disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/rotateleft16/check.go)

Go passed nine independent fixtures for this width in both profiles. Replacing rotation with a shift failed three cases. Rotating in the opposite direction failed four, and taking the magnitude of a negative count failed two. The fixtures include both signed int extrema and multiples of the width. [Reviewer control](controls/RotateLeft/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/RotateLeft/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/RotateLeft/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
