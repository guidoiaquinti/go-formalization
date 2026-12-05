# Independent review of `internal/dag.Graph.Topo`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The model visits all destination keys in rank order, including false-valued keys, then records reverse finishing order. The theorem proves uniqueness under increasing heights. The iterative native oracle checks the deterministic order.

Evidence SHA-256: `d2833d8130673e36e34dc9378bdb51b015b91cb3e749268d28b139967c4a96dc`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `176dd117f350f78d09cf9a694b41c4bdf2be68b0b7bfb71674bc4f29a251a7fa`.


## Current independent review

The source marks at completion and reverses the finishing list. The model prepends each finished node, with increasing heights ensuring duplicate freedom in the theorem. The driver checks the exact ranked reverse finishing order with a separate iterative enter/exit stack and also checks node coverage and edge order. The control graphs include an explicit false key and distinguish the expected a, c, b order.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 116 exhaustive small graphs and 60,000 sampled graphs. The sampled cases used seeds 17, 2718, and 65537. The native comparison (`go run ./difftest/internal/dag/graph-topo`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/Topo.lean) · [Comparison](../../../../difftest/internal/dag/graph-topo/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked exact reverse finishing order for ranked destinations, including a false-valued key.

[Model](../../../../lean/GoLean/Internal/Dag/Topo.lean) · [Comparison](../../../../difftest/internal/dag/graph-topo/check.go)

Previous evidence digest `e8bcf19991d9a44805b099e83f9b284e2a1e9b0ee9190213139bfcbdaf1be373`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dd16fc63af0503ed0aba9dc8c9b1a3cb1a750d5c9b5a2aedc8e5d163efa7b0b3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b75ac0557f8e249872189b6b9bbd4f8c8a24841dd8af1999fd31ae9d8b4a403f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8ffd8974c76f9c48874a2fc5cd85325a38cc2b1e4f2c5a128db6fdc35e8d6f5d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `e81f4931a5f700ad8f16ef4d3f66d23223c7904cd6c8ed639f12e040089ee6d4`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `7e7f30db62d8ee7eecf6958bb19325361302b06850226303fad7e33e5e10041b`.

## Independent review, 2026-11-28

Go marks nodes after visiting destinations sorted by rank. Lean conses completed nodes to combine append with the final reversal. Each recursive path is bounded by the node count on the scoped DAGs, and the theorem proves uniqueness under increasing heights. The iterative oracle independently checks complete exact order and precedence. Omitting a false-valued key changes the control order from a,c,b to b,a,c.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 116 exhaustive small DAG states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `61af81274c9a03cd1f2d553cc81670fd16d101b3b131e5db47c842c253e94292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c9d90fd137b4a6cd8d870242af7d18dc6f0e454874e8a2dbfa55d350dd5c1f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f1222cc4cf52c65629541c53e4e51af748786f613c4b18fcac4d420d2fb8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b742ec6a166a45c53031142f28ee051197cef6095021f9e0ff78ec530f9e46db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d778509370d8325fc6060519ec58cf70897cfe1618319f3671a562bde9125bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f51882068befb0a369a74cbc99be92b329ae5ff5d34ee99a68b54d8d66c28da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b9ec442f3e46a5589e9a59e6add8f0f1482b483e745b81a023d536f725d4e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52dc45be515a91ca6d75cf7163156f42e3f08939db078ba7778749101a851de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4bd9781a7c7a98582dc857b532a9d549052e153890f6ad1b62e228d1eeea99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f84d218b7736e370542ca53e92493e15002f6e848d1604c2c3daa8354459eaf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d6a1432b2dbb165d201022301babb69ead9325fb94523069be7bfcfb3faffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cb226ade11c799f7f33e1524d3cb587727ca33f6cb9a6a64a8488e15f2ec30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab730b943619e079c680db599a628c94a7174d02202fb496beae294323104c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7b14b0248b908333bf208075a15001d5dc50afaf59e40c6bdd6803c425e75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8416c2ec9d018c2f1c6cf3637fdc52f28e9f599b62bd89afa3938c28ce7b829f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab966dd4bec84e9e9619eb6a2bf635dd1080917f26fc9394a4c8c87f2ca98528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad619d0e9360b2029101e925b082932ab5b5047877a9acabe67a2f71f38733e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be60afe948ea8e01893f2f777de234f62578a5d9449c83d67cce78227b10fb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabc386192cb7321fde9c87b64fa09d5395d74f7eca03bd3df87a1604468af7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd59c29a497f288903d364cf256b78a13b61a50c618a8ad7ef08b24f8867574`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0424d50a5e3c11697ae4a4b8d2147901646b25ef8ba2d8b071ff93f36ab831e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc20397f9ba263a7dcaa7ded92fd6af29e924b1bb86953cc37127210bbc1b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d664ced105e28fb29c8c8bd17e4919b36f80624c50b92a68a87846ce325e822d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40e7d5e457ecbd88fe50029fe8f51045ba88255bc1bc87083e670f9e08cbce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54d96b2545ce0d0aa119814f4f884a83828f58d2a68634a872c2470c0f0ebdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90b91f4f8e349f42ea7b8ade837ef8ed7fd6f163eb1b51f901c38d74cbf4109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1057087e06529e5e5cb69b5a81c19c6c3e758f537be015d2c50c2ccf8afad322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e5fe647de822724eeb98c61b43c4016b0263ee1c09f8d0f6bc9711a708e3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdff6a5751de6bb063717984574e1399b1dd78870189edee10f8a895f87cbcfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8583df785a418923f937a2838c4ef33af52b77eb139f5052d3c87df1827fa135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b731f3dd3eba2e172a4ad0eb3ddc918622876eea128d7cae15e829ba912bde2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba1c44a9b30ff76a25a1fb3ba3d3cc11115f6365119769fa2fbb94eb771fa122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea51480976558496cf75eee6f5d006c16a61b80a86aa05903743430ce701824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0d3cb25aa90d854ce7250bf8949725b5be744fb74616dc44938c5911ee9f6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d15e469e12c29da4f5d4f87823fadf32b1d6af80dbaa28089951f1afe379a577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b180f884e4cad4cd020a6b9e804aed5f1ef280a4f2f4eb00b68a01608fdb34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808d6b7c456539e8c490e4226bcb47088733a73a2bd86b9fbec87aa942afd2a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8293a4a6c5db4a7c3911883c60a2974ece53b35e8d3ba06a7264cafc4f6ca1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cb8ee7e89ea0b3d3d681009d2ab0c737da0728ec7992f1cccdf18f98446e03c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b48bf0349e45e617ae21bfc775996422e93690eb1802ed26ead6e8e1d34c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3941b456ad22e1e5e32135fe0bfe343a1894743d2c5931a9637399d5e9893913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ef6ebb4d5dbb7a3c3015ef9464a3817b7a04747a2a7734974509ea72ff63d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45723de357a24e6aa0af3c1725219ab0239cb14cde42adf2ff87d13f59be2ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f014325dae31e2862771089be74b5ec40f4a7d9e1a2c3997039d764090ae05cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43bd0cf0fd07d13f979af272fe194e0a336d56954975d412bbb865409ee6d9ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a9fb46dc988017b87171ca1206410c52a77ae2d8f6307c21fb4a8636918c97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839dc6b26c23babf12728bfd2d5e93fff653256715324c039f0ae692be7aaf4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6e9581d5f3377174772cd6faa000c00008f6e4dd3f894e37a11e804071cbc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51a5425c4956e02da9aeca91740ce09326a78c5886b0f211f92be9cd49bd2d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab83a60a6a09e2a366f33d9e01775288175e3a0774b212de22c1d24b70591c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc01b4c06fa7fee8883ceb517b95de5d9c84d20af77391771fd2003ddd3121e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b25a3b4368952f9e373c20771c31edd0abf5b800d85b35932f8e3abf0cb8f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dfd24b7557263c16213f478dea84352b3ada70f3a667e4c9d87ea88ef2b6290`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1c4b26c08104b78764c3c63e4ec4ab405adebf7e63486bbbfd407a7d1ba52e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbaf92fa960f998ae073f0f4ba4eea94cf655c9d2debeaf96a041f3b4758a383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e7033ee8f3550194f336fe2d6f493808576a8f3da70e4252607e86c3345e5e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f38261abb99920c2432f2bf5fe2d2e02dab40ded780904a5282bf06da8276e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5a6474d719df290f8f8b2091ac5d5b32f20a4a0db1a416f2cb18d6b0dbea68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa061e132fab1dd19fe41417b7e6946e0a329d31d3b018cd87cf545ff50a80c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9522f4d1c50fc47f79d857f3d4b5488e9e215fb482913212e0c50af3d4a6c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd679f80b56e6356b978f34ed9393b192980ea686f57e29f1938f3f7019ee8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9d8a0dc457da1ee0b25a0a0bdcf0561b3f08c270f889f8b66e09e28c33b75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f790a050b9cd8fc2a2697afcc1f8595efd1ce13543a0006d1b65f68bdfd524f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46cc91b096a63bbcaa727397b57cc8ba3f08ff7622ced11ef33633bea373b9d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c6b8ad237f2410c474edbe854ff38aa679f7db8315ee5b76219d896ece334a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18db5bb2e5af45f8687240adfcdae74d29d98fd0321f82051902df58013e7388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3dc1e0d6fad1461277bf185bcb61e6a51c54e62b5635db6722532402377891c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa035a0fab585c1a26afeff3f10c193c1afb96624b42c6c2f4967303a520b73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `665e945927537b7f0d390c4cf7134e5d6a5b5b2fbe1f629e6ac915e0ae257bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `515fc677821d70670fa4f507750a27c8f89c792bfe523d67924be74566ad35e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `026ff0a01cb53cac7609e493ab6beddebb1a15b70def04ecb1f03a96af6829dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff7e657aadf166de4a59ea5e2b475e8eab812caf05f6306640545419e02683f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9678924464318e768cc4f01ed81a332d6916bca39eeb3c53bfb8b077f8b69f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `236522386cc76e038520af93b51ffb8b802adc11a589b4eabde7c4eea4f7c2c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59ccdfb399605338106b495fd2c8c9f58de65d41922d2b0d4947df0e464f459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f3b35d384547376e49cb47a9c27121a8368f3432a1e07e28505a8966c77a4a0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df248bba144ab5564d05f0288bf1daa5ea5191ac860b70b52753d1e60921b171`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15e86d8531715c85eb5e683485bef5a8424a5b0bb32f7382671c099da1b5e578`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9229d4608344b66cbf17570d3917fc615abd3549ba5af86a0e4f059e38775f70`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `430efbde2d1a66261c1b9e2186ab42ce9bf2ccced5a41e0a9d714bf602577329`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7712a9f4660a39488f384c0e0f27d0b758c7d96504ad8cdfe2f6fa324a9e18bd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `729d4832a29b0a7f0cf524a76dfbb649f65dbee57d3f4d1c18ed27313328fb7e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8c312a260f9de2d301585b2471de8589bed4d07edefb17ea0f79bffe1fa8772`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb6108788cda254f9e6a7f2d3716f649e2f95a91c876f173092ffaf8a9c87d0f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b2a7b8bb4054a415e6aeb590b58a434ba62137ba61f9a2bdd43aee707c3fb0e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1123beec68a163c8c5f43782a4587f32f9ef29f4825ee46a7d61526db923547`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6dcd48f196105371c9bb06d33172b4b0f90aae7e71fb14046f54f61f0a90178`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81b1769b98c85a039dcb15738abbdb331eb83986665aeea2b996c8b03d9722c9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a8c80a296b42b07b8d0e3d21af150fbfa5715414eabdcdba4151a5de57afea0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3063eae4cfe01fbd5ce8ac842e2053fbcd44354ecfa25cf4acc6182308d2ae2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `920230bdc6bd686dce2555b122d005dad9c7ab4b1bfe6bc8321247d2506df602`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2533eb0f1b970c9cffaa6577df610b9698558a39b5eed611f1598e05053365a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83cc50b0838513ee314b9fe911481cf7bfc056a6dbdb1f01e655e55d493b17a3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3719b51dc715d29610364cc27294bbe55b8eca8772cbcf7755ae99628024b2b1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5da76ead3b5f42ac179204b63be587a632ef35c571f73501ccbdfaafd184d9c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41f1c2b58b5c4b6d802c442a8ae2a699daddb8c9fef2a37b67629274ab2e678f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31730d683c04af0bfb3f9284a6fcf587170a1eee330df11d6be33d984459e352`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `787f65d165603db76a45c623c1896e2a6227eb05e57f449511b9b12f728158af`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d1d1df4770022e37bb33c498c1bf8ff8d7c3b74198906b30e790472c8c6b22c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e89503c16f20478a43aca64d16fea9e313f20f5d277b9cf7d1f2161c77dc43b2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c3becd85eb98edae625664da3e6017f3052f2fc8b6f029472a7ef6bedf6450e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b37b06db0fe5c8799c8c32a1152e74b6b6d6666564b516f6c48ab697d5dd4aea`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a26728cf7b6b13a6f7215104537d97a8fc6ad8f01a19a2512cec07f3b2b346e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90c3d437622b1cac23718ff3f6ea43541efb0b3c6d3efc428883b37a9ebf039b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0fd4070ebff843ccebb2d0ec3c6521a144b31e8271dcbdad2d3847dec6fa261`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4076ff4fb6fac3688c277f5c08dca9cb4f814b0b716911bf03ce21df9ecd8860`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7feeac2370c090670951130cf1b8de2b1617698b8a75d7a5fd222c8cc565158`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `572c6fa23f3cc770d2704e7b8adc3a939184d942a8050733c7d80e0a35922b2a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60b3450cac898d51644d4884b6104b2dd4d1a29fff1d0635831d395542181ec3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c28b7c986b9f99d906965fc9aa827403371defc05fb9b1354f1acabefffd2bef`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1e6c152fbf79cedcb36d2990db55e9e37ef4be4b4730d534c0cfdae5066b6563`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e69f3ccc3193b9f20533f18757de63105bb20ae2c0a8de18c20dfa0f2dda07aa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f52f1d711ad50bcd41849732e7fffa775a18a4ccc0beb110cd3103e30748e639`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b51b5a82f990321f2967cb1a904eb9cfd3592829bcf70a491f21513e3fad7991`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `83a50a60d43b8595c6dec5593a2b806bd0944aebba4130dce3ec8c9a0701f0ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5842fdfaf5ba1f3bd91bbd0b003bbe49fd989c8ae9063007e3d88346ea94201b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `59fd37ee0f29f0c706fd7753bafbb242c0ec4283fbf4b4402f7dd0c1c3a5fa64`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `225e76c018d374d65697effcbdb45e3e23680ac7e5a642174aebe769cf733988`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `363d2d35df4ced55d12d407e0713fb54bb8a9a0bcdd2a64be3ac38d7de290664`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `27f02a2e804752c30e185a7df85ffa6a7b89c3a3b444c03814110801c30b4803`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5be9f23e92b3468f800dc55429f7ae092171c4a682b5d4446dce15e3429ae94a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `341bc037a0c3760276a7549732641caf9061e9786f39368f368ba2640d43015f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0bbdda485ffddea7c9d70164d13aeab75aff0d1ffc11239af1b874f9dbb7af2c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1f8d1a74d04579b85b8bf6e4f4824e50357a45a73e26f37fa48191f6a1aab5c2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3abf12466856e6ae90ea6c1e46f52cfe7e23c280a4f67146ddc68cafe7ca813a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9a951e3d20d65ba232a4275b51f504e6baa807e0f5d6df6f8625362f995e1725`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2ec0811e989e94fd2e9e32708f3e49627a4ad75ff671766f2066d0205af4898`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d765423fc9e1a9e687c23d187f6c3c61bd8db0a651aba4b25bb446b69c61ac03`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32ed19d1b60eccfd4197b74c3091ba9dcc31debfdb3a609019ad4ec938a52af4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b7c2e99dfb452dfc6de437cbb342056adbb840bc7e50c397c4948c7d7986e4b7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b28de1b8d68204ecd7676d8ab0458d4e481b0375152dcab6a685e34af88859b8`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `7bc5b60746d3b69fc83a1843986524435cce841c9dd6a44795808084b81d32f6`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `ec3994e70eefb80256784ba39547720f9658db9ecf45d9bbb6e6803386a53a64`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `6ec712c28e1e5d84d87db893567d265805fef53789a6ce08a3ee58ef8e1e5404`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model keeps completed marks in reverse finishing order and visits edges by insertion rank. The theorem proves uniqueness under strictly increasing heights. The iterative oracle tests exact order, completeness and topology on DAGs. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/alg.go#L23-L46)

Pinned Go and Lean agreed on 116 exhaustive small states and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. With roots a, b and c and outgoing keys b and c from a, the correct order is a, c, b. A mutant ignoring a false-valued b edge yields b, a, c and fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `5d8030f6c0cf934b0cb49a6134438547e4e5486c6a021a62dad183a8c2f1528c`.
