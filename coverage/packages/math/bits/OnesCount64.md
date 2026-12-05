# Independent review of `math/bits.OnesCount64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes population. The Go comparison uses per-bit accumulation as the reference for the source lookup-table or parallel mask path.

Evidence SHA-256: `55e4fd1158107f2f0ef4db933bded9196b341e70763c91fe07350275de9fdb0d`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Population.lean) · [Comparison](../../../../difftest/math/bits/onescount64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `71b12e9f917b5b87fd75fc31455ab964e62bf009a3aa2ff9ebff11a6c3c48c59`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9c64902be49d2cbbee5c9dc474f79b30b12652692a50c2f108328d0ed880cebf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ca23259ab1f401d3b9d1f67c46f6a6b6880ea1bef7b09e2477b5a3218c4e3d6a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `36e7e3c8bd3a045af37a2ad7d5f591b8007b6e9018c84a0fcfeabf7e6997b774`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `ea49a78dfc84265fe702ce82068eb126bfdc3a5f6f971899917c4a235ce0634c`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `ebd642121d0fa5df52117bf992ee2c26420d57aecadbea1ddd69395dcaa4fb8e`.

## Independent review, 2026-11-28

The Go body first aggregates disjoint 2-bit, 4-bit and 8-bit fields. At the byte stage the shifted addition fits each nibble and the mask keeps the low nibble of each byte. Shifts by 8, 16 and 32 then accumulate into the low byte. Each field sum at those later stages is at most 64, so there is no carry between byte fields and the final seven-bit mask retains the low-byte count. The Lean model groups the set-bit counts by halves, and only the final value is in scope. The theorem and independent driver both count set positions across the entire word.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. In each of default lowering and source fallback, Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs (20,000 each with seeds 17, 2718 and 65537). The independent control found zero failures in six cases for Go. Discarding the high half failed four cases, and counting nonzero bytes failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `07b16384bb29ec55a39fbdafbb00f6ff3a5bdb7bb117f8a3c08b3f2c39c212e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `290428e88411eb4a02578f910bc5cc6f11f1e5c58bea50f5a75185da1e6b74d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0742234390045d5ce205998ad6c37d1f4744db088f39159b6d8100e275332d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04da7e3467a02c1302bb514af605945a992151618c4b1556d395615746dfd419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd86d9cb9f191e7d842b5784bb286e3a299614d55c0db9b9ea8c17912b9fc89f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f291a3d43d2a5b912c33a41aca2debaaaa95a8cfadc4881bc23ae9466a7cee9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95dce71ae40fd8cb9210f1b483c9f238031faaba893b0f3d10613361c799ef5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927c39fafc799532b6e1a449fb32cb3282ef6b11a40fbe058b8911daa4a0225c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4b52b587f3051eed5ced9cd6420a8233a8713f4697764bd562717999a74f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872fc6aaf0f60b3485b5143f618efe7639a9d576775daf51e33f14942e962a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18416136a29ce6e884262b7aa404f51d7b57a920a904dd7adc95bffa94641d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fded67e9b7e34fdb4fcc6068cea4e4281da5aac26edf150272f562c3b42f6178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e327f778b33bd422150e624b810470159dad553cdd1a2e9e2d4dac5925373be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5b1610faaaf653d7b511fb291d17c2c6de5764d4fed1864d9ffed4f510afb6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30e2bbf28a2557512cf64135df8cb8bbad9b551140511a14da92487ab3913f88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc5989d176a54d0259e5b995fb992101a29119a8788e40add5ab37a4cbffbf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8ec04293b680dee61b2f943e1e291d2bf833f3a7e07eaece49a80a09c13ccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b53740d9ddfdbd7dbd977356efb4a665f81a0b6e24bdf211a1079706621e6f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f4f29e0d94ac8252bb9fa769de1b85ceda530d86bc824305aba0b087f8cfb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1b5f1b2d1e57192d64e0788567b176f9f8ea1c606a28d8300e2511e51235b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae42be26d3f360783e31e90b89b63d2400cd14369d18e4aefb806c887db039c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800eaa6f430692b9d85c3f969ec99a473fc694e68c97c1b563d4341befe23f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd459e2f6f07749cb3c4d80724de8f9fed1eb1fb453736a8b22016d36653a9a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d74856c0fb82e3d3b91c9a54c639c5de63222bcc3b1cd36cdc55739bc24898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535bd2d35e5cc32c994eaec94f9a6fcd5b5e55055f18b91fcf56ab2e6dc29c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26729c5ffa6346a869dd1a502afad85a6300b33ef63f39f1aaf66bb3c5f7223c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fbd22f247816c9e118f642470f155e791b46972ca313da76ba531f85df2b590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ae8569c4edadb0c43b44cd2fa1a6a2a2d4ae3caafb0355a71246baae1b41d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `723dce198ecdf13013ec7c63e2c80643699e8af752f08b1d49120c2c528f6525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7c447e2b5e70b340ecac064e8d2abe3deaf918894b238d744de8d6a891f4a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221d583a652652ab4c6e81eb3469209091d499daa4710fa754aaf8b3bd938e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76acaea05ef0eace2907e2078089290863a45ec4cba0acf24344421cf68f544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b617515c1f99eadbca16f0bf855a50f16f3e5a0df1ed5200d2b096c15a9893e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4019768348e983fba6435b4a7fbd2231679bd53e46f424ce2e06ec1fa0d6316a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed324e9916516bd57003307ed2f4005fca359567a445e74bfdfd51bae6517f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3893bba3490c6722dd97ae43ad2808cdf21984a22a20e94c47b96eef8a1d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52db9f6f029edb5214a8e939d9f36bc0d3a6a1854cb47c28d3baae66359d63b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b200d60ee9e0bdc547c3a822aa522547031c54d329b3a6951ac96e1c2fa6191c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a5eff3f3e2d4f7da13c73afe7b4349f5bd783a5612967683f90b24b973c4a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d33bd628c225b0d8fbf35764bfc46d0c4d74b583c205b67d53636b392439d5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed13b424e02decdce943f65b8373c9e7525c0cfb1f1a2189502a9c56edf3257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6046a480c4e439c9087cc0c4e5b5a95b9dcd0e63c202385c1afb2b0678a9cecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `034548d75ef93eae8080a26d0ee503dcad40487b637ec381a94752f4efe822b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5badeaecbff5f6b47e0a1af02af47301574e2afa864836ecdd8f13cf0917e0ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b822b954fedccf8af1a5dfd953089e803321d6ffcdb7d8c034a22f228c1a3ea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aac4ee2fc70b2615a790cd49ce6f7a89aa6abeb093b412e49fe6a48249b57cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `905cf8792f03333f9b1807593a23b3004f26ea47be59aab7354418a0d0e0410d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `520e36eb9d2c9d461de936acd0e439c7ba6e431a08c01b367734d7412e0b3d63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c895d2a9a7e63b0af67d679a23a9d5226cb4969c8d36ccc7c012e15a41a62500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac0946632de39938376d94db05c069b83d23f862d41f551dfdaccdaacdcb1bd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5f63e6131c08fc8f7a6989f374f8154cbd8cc3911f475a2935647b288cf89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5eedc4cde225654c790dce7d7e9f3107e14b79eeca82b16c148f440b3b92bfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86194ac2ef9edaf24649e9e5d5890038ccfbf1e98e0f224b2deafb2f08bf5829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892ab06e0fa112a00cb733ca85837347b79ffb76946d9962c654c61bb0e903c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d71a84e2adbdb65c19a1d39a0cf6cbf821db3689dfc69d70133927c96c10f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c8c05b37fe48a73e12f3b541b830c0439fbdc6c7ca0a409f02d626a2ccec41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607ca5c2f8e9a49de9dcce035277d3814eb4ccc31643515c1005c1a7464fc606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `749bd536aaf54f2657882b0c25dba45120519afe61e4f6bb9fa9b5785f7878e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3465e089f8be1b67e859da88cdb4b506c4bdfc3aad83554f964d397023176d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acec5cfc667a45f9c6ec1f37830397e0468957bcde4c1f76ed2b948662671080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08630aa71626a42f647deb10545f945fa402cf73b41a644e0c040ee37ea7f378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210ed6fcd8188a99c5a69091d65496555ffc25fc5f3149b9b0eeb3478f8ce92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fe78c4a484cb18ff2f912b6b7be5a8067b627732c9fb40ea1cb8c7554305fdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d450533f209d5e16e9ab4b4679c63cccb5379506a03a5c847bab70cf2f0f29ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6995a36a3b0cb023945abb99104e0dcd7bd21d7866c32e6e4be7ce54ca2c456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb341e099753632d549f096740f9c2fe91171f3761f1005cd7daf7375066d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d6147a5b2c7633b67b35e8177fbc1d2818845345cdcaa74f9b7553d9239407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcf594f667f37ada532de77d223ed8dc807a5622bb186d9203b511aa4ead432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e29739913874e4a8afe5b9ea447c830a31cdd3c6ada63c56f8c01515c6a26a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d861295a6d6ed9e7ec973c8436df9c1b21b4b077fa8351e1322ef59f4f27496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b12919c6045d6f572fdd675c3cb52aa58aafd77ea90366446c272bc8f11c48d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3914de4f44a1d9775b82a780f30e30aea703566a343d297fecd961578436f55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b95c442aadaff9207f742e507261522c2d758942ec4ea2035a964b18631142aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9345d093488cc1136f74b283214c570176e734ed139b522146998a3bbf048a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c48b13e67718e9fa229933c120c28118ba1b7e675494759903a1c875b06f7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `250fae75a4b64b5a2f1a1eb809104be1ce6c4211761b83aec56823a95ae4f743`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4e4ae2e50567ff7e4a060ade5ec3af4c321e2ec66d202db4cb9fc9d5b331e24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `509506857ec682c92a7003b3113422c62cbb691ac2f19e410887d2b5d2946d68`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `689cc22c653411c268159d677b946d217715332fcb7a62d3487ba57ce6273ce1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3de659b9104bbcf0d4445281f84c548bce6db1ab985dd2d07946ef962aa93548`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd447c2a389de58149f2d5626686c6a2f3eeab7750ce75c39225c2ec69789a14`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9391bb029600bdb732b0f8d8693a136be3a5a8debcfbab24c6f489bc22485e91`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e39dcb055c61fe0a5f44ffb54c740794544c2d6a9f7d6f3051a1426db97c8bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e55176e729e4f016bfd0a390dea461245a29cf1c30db9fccbbb42e75313054a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f630976a377e3a47fa598e08c49f6b0745aec9a25e99b31e8bfd33a8b8693f70`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f943e014be09efaf0d49860a796a92e9e9b326b59fbeffc0afc7f162a12af643`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a98d2539b194bd2cbb81c1031ddf98cae536998616dcb2ead9ea083fc3168bc7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41f2ca7c029728a53efb29a0085cbf840428f4a9eea5d42c2b62ca56fb6d350b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46897135c72cfadd64081ebe2a3e19d056e19f3721f55d0773b2cc1208f76d17`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e15902c397c88970d1bd16e7d96357e436d237c9edce94855f2658592f0261ee`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d4a3150ee0b3a1d9622c4c8ad419362c00e55ae16b9c86d6e6fea8d9107cfd7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cfa8c2559e7f61edc07f380a503e3b280f81aae78720333f4c25ea9b7ae8385`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f919ca750012ae5ebdefdd9345929fceb3a2a60dd5fa8900d9ca721a8b310f3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12f23486f514045db9469bc60503cc27a64d4d9b699849c1618a26d581873f1a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0c01b44dc2a407023712978e1e2b2bb0540ddbcf090776bcab33062009eb8b6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ae1ed389f1a0782b05a5c940a51b2b38ba64e54448ac702dd8ff8f6ce7a9af4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29511fe5805ad62b91b2c90f5d8b781674faf362f33a47ffe81bc7290d6854f9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d9d2ca5f2746079fe448139954229cbada35194377964d25e00946dc1142764`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4d632c7da9a04eeedf49bc27327d8e8cbf344304c0f10bf19e0429fe7f95358`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b54b56041a59ccd6eb3f61b815b89fa8a47686622f9cb619e13a76347f5f985`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `331ec70189bf345b6aff9852ad1808eb9a26928ba517bdaa084a5d3c0ce44384`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ff5e28ae59f2c0acb9278c9e9951b4662350acd9ac5ac5fa4776c68e323d013`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a4c6030d9a96352ea7f66258fb458a08681d751a59374e0c3aa3eb27d17b6cb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `932bbe25b9c73ecc5d7ddad253504242c7d07bf3eccac4e80da22b1dc99f2d76`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a872dea2d39c20212852ae7702a3e3304718c90bff7d91adee006b3a481b72d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8221bbe998fb2b84888c549ba2090df966ab5c0d62407d5f5e7db5c47f0458a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c51f0ef0b0aa5bb888e3e5238bd69d49e42c9fba4beaafc0adada4cccbbfc738`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6db3220b287118e19b22c237b2b901c2b7a9ff0371b3a7a517e3b1060d7767cd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddbd615a1a5bc5f487a7ea37bd6b8ddacb68ff05eab77a58f56be3cd6c1f14df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a14ffd96479143dbe9c37ac31231397871ed9ff20c3dde86e25582cca2c13694`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `96cf57cf78e14b6f1a4946afce03c2f27f34be03252a40eabe593fde69d124a0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33505ed1edad11dc8a978b57532203faca7b79fa36580a95c8287716bfa07b41`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `569d43e90cad34ba2ad8f8218359db6ad6c483afa4fa459b5076209203a24ce5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `53da651a3cce9ef944396cdf2f18e4004d90e66d301e747c4de7d7686d146277`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2d0a04f5978b847afa9c63d3e395fc0f8a6b99bf47b617a616cb6c2a8b0e5963`.

The pinned function accumulates population in adjacent fields using masks and shifts. The Lean model sums disjoint halves and proves the resulting count. Individual Go intermediate words are outside the claim. The kernel theorem counts the set bit positions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L116-L165) · [Lean model](../../../../lean/GoLean/Math/Bits/Population.lean)

Go 1.27.0 and Lean agreed on 258 boundary cases and 60,000 samples in both the normal and intrinsics-disabled profiles on darwin/arm64. The sampled comparisons use seeds 17, 2718, and 65537. The second profile disables intrinsics in the driver and math/bits. [Go comparison](../../../../difftest/math/bits/onescount64/check.go)

The shared independent control passed all six fixtures for this entry point in both profiles. Counting only the low half failed four fixtures, and counting nonzero bytes instead of set bits failed two. Run `go run coverage/packages/math/bits/controls/Population/main.go`. [Reviewer control](controls/Population/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
