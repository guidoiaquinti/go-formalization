# Independent review of `math/bits.RotateLeft64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps positions using the signed count modulo the bit width. The native control distinguishes direction, logical shifts and reduction errors.

Evidence SHA-256: `4ace046493336288642a58ec7768c2486cac8359ac38acd29802db62b9ec30f1`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rotation.lean) · [Comparison](../../../../difftest/math/bits/rotateleft64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `2a044874ac6af46796d865ef982a3529890d34b9f00c434087a49da246d2e602`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a9245e115400e693b2b4dabe0777955e456d9c9c66cec863e9f4a8dfa69109b0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `577308abf1b94d386f0189af09fcfb7fda9f384e8d772b4e99e3904a74d7f184`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ceef725f4b5048c7f81070146f6fd4d1c0c831c6d83f51abbfd39ae3b48db275`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f5ed94cec9096210b3e743d875ef8d64a561e64306444d5ed1dd15e6e61848e8`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `33c22a969548ce9862e53084ef84914eac09ccbb7f34183687f8b4f688497cb8`.

## Independent review, 2026-11-28

The pinned Go source masks the unsigned representation of the signed count with 63, then ORs complementary shifts at width 64. Masking keeps the low bits, which equals Euclidean remainder modulo 64 even for negative counts and MinInt. Lean uses that remainder and the same complementary shifts. When the residue is zero the whole-width right shift contributes zero. The theorem fixes every output bit from its original position, and the independent Go oracle places each input bit at its rotated position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,596 boundary pairs and 60,000 seeded pairs, with 20,000 each from seeds 17, 2718 and 65537. The control exercised nine fixtures, including negative counts and integer extrema. Go passed all nine. The shift-without-wrap mutant failed three, the opposite rotation failed four and the magnitude-of-negative-count mutant failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `6c5973c6d636075e9a06305008af5b49a6c9ecf0fdf090b942204401711402b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c798fb90a3941e29733fe65add039520427589e135e77aeb1dcae1d66de5dd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e817b12cf4b93587f8affc90555f5b9c70ae3cdfbc8f068822d5eadbc6636487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdc04cfb9c0b55afdd3c4653ca4b4b31ab07e6c0d4f3e2d0aac01f86813ff8b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc5b7f62bce8abaebf7ee02456bb46b30d6ba236080fafcedd8be7d213599c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6705e01087d741d4375647ab780ffddece01d91fa86fa6a993a8931caa53605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33db3f2d9101e574c9f512435fca67ffade8159c8ef9f06c574636e0150e87c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1cfc75edc1e5fa55282fbe22344f882e450fcb300c983ddd1f5ea835295786b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de41f04b961ade57d52b39ad3f53f15bd1a1a0a1e938942cd4deac5f71c4816c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdaba96df671c8cc663f7cc6de61643515c1e0a517283ca4677280d89eaf6ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3871c2b7c7fe4017b61de0a97f633d4739d6d76115a5b4449b1c7cae2bad16f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b8f29d776eafe513eedf3c180b63c388336af51fe6d269403a9ad622ae43f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b8958c2a1760e9e4eb2c33977d6f51c7def0691e35388b25918ec2a0461a68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff33524acacfef120fff8915811374887e1ad7e2c854f0c7632716428329063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6519ba41e934ad647bbc663f39e9f8397e0ad20e5056db530ed20c167494b3b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8224cc23920562473516fed91086431aeec6aa312cf24d2cf0e16dcbf4c26f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f599017885dacf651fbb39a6cbed7337d6e24422fb32953bf2b4f2884b3ab9fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e20b96be4c5092899cac598ec151a43b0ec5ef26846115f4684628e4a4aed540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912c5ac1ba38dbbeb1ded8664a5049a07466b8a344e6f1d8b06d47fa16e954ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69797e38d066c26ef51575681d4398a7069568db23f27cb28bb7bad5621d2ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3745f2ddc720dd597d333822e77af208fb32f5820fceb008b29fb7456524ec3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a73fb67ee10ea161303b4ad4cb58b45d419970782c1cab5b4ab0e1978f19a2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200cebd7b46e86d584ddeeab8e72ab3092d648a1edfd8e45fbc9366409b334d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b29504256249586b86b838f6c2c21bb6ca53d7ed6a47901c2264b9047a7031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37d278b477bdacb2c05ea85469c5c28df9352d366cadb9392e9e6795071dd4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b7b9e38f98cb9baea96c390010a45998e945d9fa70bed88265a54999d76af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d18c6cac3f237cf483c8b649975e2b6cb3d5c4ac40cdee31d7325622fab97977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb37f9be9f9f4673de5222ac2339fb5bef3e4a215dce16923ac6c2e56189918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b27c824c75af7c712dbccafff10f6706031c20b0ec1ae8e62a2a6e1e01e68f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce822bb94f555425a7101e37d3a233738e9b3dd635ae4a7e1d93d8ab0d7f7162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e766f99b0084f2d6aef9bd1b8c74af748b2ad1502e8bdca00404acc29dfaaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cb15dbd5949328d2dee9ec0bc7866162e9326b7c5710c81494c3cd02ed792b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `062e01c2edb4b868931f1b402be8defeae808b2416eafc82f651198852bc6339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0545250ec5046532339596e002e1fc7761068acf19c0763fe337fedfaba9a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e5750e070175865fbdcc4b579fd1474d54d720fa037e24bd98ed5f0029b8f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550f09bea83e755477992c13fb10a26400a9e089c5b86f8c682879b311d3ac6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b136dc03cc60b80680998039ec3454593e88ac63f9d477f72754c5ed2a200d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ca0547d906c4f59d64932a39f3bd627399088afcb1e24321213253e16674ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b62b65e3b22a75aab0ad04e6fce26cd474f623ff9907228250103782aa92811e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028d75b0f44999dd7772ad6dc4ee285c7cd713923e00082fc934a9081d03ed9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9ef502255d02da875ebd6c64ba8a5c60fa29e54ba5a457aca5f43c45fafe21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7bf46062c7b574a4a150973e46022ec9039c35a175125c62bf44644b4ba2d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244ee07d3a640be51ff6388b62d78ea43c23d65a7c335fa4b26c9cef5c10c4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c8c3c7fefd5fcb182a218ff3f6b91f627019f3441d5c2555f2d38aa21cfcc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8128a1a5787a4fc7b1c0a0b33d5a3c33d8ac7f97e53942a05207fb0d1657b7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432a4d987f986523eaf4083973b7956c09337db0e607dfc949291c272e0aaf31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2e520c18554cada18337efb48175bde1688bce70845abb1ce449be171f10e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1652952c22b1cacd5f87a19a8e00840ac8321698e91aeac59541966231e0a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2887360971430be5c376bf0cf618de53394f1612ca51aa179031bce7027b44a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `574caf227db090ba65b00a10547eeedd3da2227066608f6aba03839ffb2894b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5e860dd1190bdf88342749bcf31ba898f5f7bd173ae6455d24e716adfae5ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0010446c504689610e4392bdc393f961a338969893aef948a0855246dcab7ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c76d862933949a9efc48bc770b2a39791e0b6711b0e12612bf944715a835a241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de16f55ee40fae34b43aaf9fd8b84227f2412c232038b2396c28925043da4d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2c40e726fae2c98e8efe58a0585e7d7b7da7894a51c4b5fa37f656cc818686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d40b8020f94c0b856b755ff48799726052239a7bdbe75c795735ee0c2b2e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb5410177f3a3892516dce718147540a5de4a60417d7c828702e6443e55a691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ff0eff495c6a3ad7333590894a3950328f0868ad2cfa4bf5e61c9074715f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66105438e968c4504ba17554a55db5455d7cfb2b81dd87cfd6bd28a49b55368f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc45fe679ee9a487390bd5b42db2607b904b87d8db7c1235ae91036888e47f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41b07077093a4a16f57d30348d85050e1b7f821f15eb429d530fea76b9d8735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c791e8c931ea5051bd5e3d37acd27414f540a7be9ab8e89fef5a6efbb627b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e9044cc5b93903ff593725d5c25774cf8c3aae3fedd9c499dba7435cd90c498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be8eb9140edb21f6c5a7c99b86640c34693a28641826ec60bfc5da47972b1197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb1467e1b87d98b2aef26d35328084a00a81f8a0b9b32172f448274ff14f46f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5784fc79381e927d0aac775d72d8dc320bd1ff0f1d207978169a80769a91319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0626d52adebccdb585235a24354ac46f8f6b9dda06f1defd8197c7f13da9951d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8449fafb4f2b32264575c1ab3e25dfb4bf514ce297e355a4c5ab685705f2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569ebbb84e451c3326d60d9b548316780fd088e13b1756e51de955cb165606d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab566af1ff9563fb52eba24e9bddf4afe48a8ef4940dbc24aba3b8bc2b787bb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2714c13ffc050c2e5ea57cabf54bef4334c64c14874a44a34b1586b2816e5466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfec144a95939a5048c0f489ca1c162e08f3fad2ebb58d4cf67f63cd5c0f8976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24bff0cffcd99d1c3c6ff46678257622c9f52cfbc9d53087c7409a0daf07436e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5795788d9e3692bf6d7cdbe91c8e0e35610c68c7d583a1b9b6d232818b25868a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34223fce7ee3dfbfbcecbb7c0614baaeefbeb8cabf00de425f557f55c311150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bccfa1455c839920384e67f4adf0a76a4e67d5ba713967517fb2c0ba63e68bf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `275e2de0d54986a7476f92a249a836bd27392117c29195847130358a0edfe170`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d7a40172a5f6f9e0267f1d42e625f3b2a4ae18dcf7b5f8c34cd536332524627`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9770c8d653789487a8a0a2a7b31d4669995554af6fb7bd85ee2c057ac024e697`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a87a2cdd74ac566e63a5d5f1290117ab3b6b729a894f8de739d8aafe5a30528c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1db11cd39e0ee050b782215aa331c5ea82239981bde8bd807f8570379a560f2b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae5cd6c60bb6d52f30b9a5a58aedbe64b7d6a9cfac64c4ee52fe034cb989a47f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256611d56a44da72cd980fbcf849b07f7d7518de18037518e157026f03a05ea3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6286ec9985a78a5251fc6b0425a6fa27060b2c5a56d7bfeb7222d9e5acbf7923`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9f81b4ac320d62908fccc88d9da409ed445996396f0ebf06875246a80d86772`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `187648e094f50bb1a9197795ac72596568c12204dccbfbb54a3acbe1005a2828`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a6a9b67e9e1cbd56eb84ba4f91c85085eda01f0101843fe670bbecd1848b517`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3b7225706ae3fe0cb36dcbbf64eff9bd56753421be378b2057a8c8b6c122c1f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8309b33cbe9b7319a8abd1955e0efd8c737adb5f701dbcbe60828f2d5b351711`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e254e613af2889c00f10f3fc2718b3850b00f79f0200f54bc28508c17849cd30`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63a287ea70c7587b51ea31da85412dc0a80bbd4a6c504c02d9485aaf82efaa91`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1ccd41dca93c2ea3f405f075a573b987a206c548b407885a993e6763a07cd81`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b04dc9f76bab15059c3a9670b0272c9dc6e8b32507b455d486145ae96953f0e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22e066d0740ea9c8f46c77efe26d80ef6ebf0549775bd5d323ace39be6210b0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91dee00040bcdf921708af427289405a28554689025be0d1098a6059750bc095`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85ebfe0600d059f88026bd07847e4b0fd2523d7453984a4cf017fe3abe779263`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3559662400a694724d3258928c92f77b0b61c334edc446f55319f231fdc9b242`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ece174d99024f8eb805f55b98bfd46795d98efce7c0fb894dde5cfc04d47806`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8b3e40c4804cee214f0587ce3d8b57dc911fba7255c059c5c757a988b1cfc73`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a7921d32aa23bead34831b8d158425a76d3d5db970fe6e92a1453de5a32b906`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `381cedb1855dc6e2f65cb0191dbca91946170f50d1a3673468c0be34a5d9fa89`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80d8688e0fbc1f2efcd229554c9c5dce1ab02567017c0384b1bef286a9dd3daf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bee08579ef565503cab8a4c2b8ed1c50dbbd0ae486604d1c15339513624ac81a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48e338959ea52d770417321484de1336ba3ac0d2a22edeca46775a9caea3b9d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbc33367ea280b08aab90e07c4779ea83268d84ae46b12ed2d76d49a1c01108d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `843562cfa85104f22ddc80ba93f5b5d9ecfa841150289685baa9d50ee98a489e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d35d9c97962db68fc12fcaa92fc17890835aba4d7843e9800695e2cd092ed5f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec213c0205c8374e89583b5178e3b3337862e7bffffe5b738b3e03823c9c55fd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a1f2d3a0f0b9beffc9957ab0bab76e0d3c3e4387b73a98f084b4826bba61b00`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `eeb6f3a91aa9fdbbf3b66cdc9dfccbf3c1c66493a9210249d8bc0fb3358dbe19`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd83c4ffb6dc27ff09a461aff56adea3c51e8a0e82e60542ef9a0982f84b4639`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0606468966384a869cb85f24fb83d8c803db9aad9ec9bf6c646b4a0a67079a4b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bf1ce30bf307be72a67a1318e2f010c10512360eef61e02517ce39ada0e15bee`.

Go masks the signed count after converting it to uint. For width 64, the low bits of that conversion give the Euclidean remainder, even for negative counts and MinInt. The source combines a truncated left shift and a right shift supplying the wrapped bits. Lean proves the exact source position of each output bit. A zero residue leaves the input unchanged. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L214-L221) · [Lean model](../../../../lean/GoLean/Math/Bits/Rotation.lean)

Go 1.27.0 and Lean agreed on 1,596 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The oracle places individual input bits at their rotated positions. The second profile disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/rotateleft64/check.go)

Go passed nine independent fixtures for this width in both profiles. Replacing rotation with a shift failed three cases. Rotating in the opposite direction failed four, and taking the magnitude of a negative count failed two. The fixtures include both signed int extrema and multiples of the width. [Reviewer control](controls/RotateLeft/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/RotateLeft/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/RotateLeft/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
