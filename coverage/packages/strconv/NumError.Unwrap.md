# Independent review of `strconv.NumError.Unwrap`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/NumErrorUnwrap.lean) · [Comparison](../../../difftest/strconv/numerror-unwrap/check.go)

Evidence SHA-256: `bfef067a89217aee54609f56b9bb7e5a31dba0e65c6025ea4a1de55ba27bf4a3`

## Independent review, 2026-11-28

The six control cases include nil receiver panic, typed nil, and identity of distinct equal-message errors. The identity and typed-nil mutants each failed once. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `b177bd90202f4926a11b96c952fbd7cb908f33febddef393d21cdf919100a064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8734e463431bc9dab591eb66c032496dfe264756547c6f5e0057f0ac5acb533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510e7d94b70357409df9f4cc805971c46378216361d2602b0aae4ec7023779a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2947a94e95d1e808f56ef20a2eded8d5e656f278a382dd63e70cea28adccd2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `983f4a56b4c5af487dd3bf596f39504e683624499d09aa7886e69f5ab60a003a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e92115814f462a1f00bdba697ae0951950aee3a6437fc03b6036b3e87585630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4009c0e1761342a3dac3575aa90aa017c1c93e5c570c29765d8173e9de161b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e5bcae028cbe4059bf1392fac74a756ecd9cbaa4446cb1a71643b0e03471af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b0f5504238575f1118c5beca23345446e75a50c7b50d7190bade29ce5ee644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5760ccfb09c93e62744863519aec4d30fb741519de264ce97989392f20be076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfaf000d1ef4edad61156a88b0abade73e6321274f42072a0890984305b6e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d69797e4d5029497feba8f3258acf655dfc448e0279c689310a8f32785d1be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb94fc6a7f51749fb75977da1a2b70118720692b1e5425559e6e6937163f606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3eb61158166a3c42e0ee2ada1c6f0b2eb5a8b478b3bbbf1b37e527031049f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd8ee373f355d5d5f5ae709559211b419338b7c8991c72cdd4c38d78b2dfe1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdebedb24754bcada8349519e0f9246e6cffabb2bb0f4e7cb0b93e9f3e197c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adee81f5ae4a6bdefd158148912fe11675967a3e93860c9f5566f6e544696777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f880847ee5fb33aa24d747c79c98f8b2cec182bc834438babf44726756adbb54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4562fb1e1595a4c2b23fef8c2535995a6cdcc7995f152e105049b7bfddb4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd36d4b84fd03e247e2891cb3a98404e6b6f6f5d3c22cdcc2a7962a5548396e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b7701cafb01f77c6b50b30b07ae6964a068ac248490280b51aa98d5efa0cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d23ab6c8029c50dafa0ac57ece5eff40552673ac2cfe740d6c480a6d40c2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8459b4e3fadd065b8aaef02a8be305afe3c86baeab7641233f7368ebc16ae6ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b18445e5e9ba3e670f193080c6757c9767097e6a75672afd4d6135e477365e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fb897aa21808b788bdd7faf960ab80e80c2ed3cde64bd05f74335c4cb9b4696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9bd4cdd5656a4310ae9a38ecde644df68bfef77fb54b2f38e9f84e65af75ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b102ce1c1bfc755ca5c0bfc54532572320112d1d87b4a69c50ab4f99adef1c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b0a0d4533d6e9356a2470e645c5e99877a5cf24751ad50c215b5894ccf90ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030472bcb12074cc924536a5f15125ed3fdfaf2e28592aea954353e708100f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2b459d1b001b38960c579577b906980f08daad3b7099d4d6c323668750322f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24c8b2eded1570eee548c9cf4008d54b95f0053f1b2ab1f219a6376c903fa6df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d5e4ff0770a9de999d61b4091e553f3eb67efd0d05e4dda0525e09a43190e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60f62a561aed843b741468c9cdcbdb95d77645191d69c2b6f4235d19c331d669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c37f5268feefbca627d54334813db9ec9c0da2f76f5ea17d03726d4c339c649b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05a697ad8f14d59212aa36f6fb8844c5f46605acdb0347b5e9d848e99faacb60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1436a9da5fd939225cc61b16f3691ee3128ff2e346b50f5d9fb3eba4634987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c02703aa94c3f5f1ea5806f3c7df07976b9d2f3236f0f3b95a255dc0f89a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd4612b320fc77a1d319b7fba21b22e162c52bae501c4a0e2bd9c266d753bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f541217138fc1a660e40636928528876c3290dca96196c6a10f760932be3be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77e85428bde17ac4501036dc044a245c9e41661ab2dc9d8e73813519fdd2119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b367c3a57b8a0cb8ff19e3bac901140cf3e8a890bff352bbb153fe0439ddbe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91f13f64b6ad74ac2669cff1884fc22dcb844078c8c2c5bb095f3df9471c503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1965d403b5045da19e9eb3fc3d6ea049d4ffabb7932c274d5cf2b3863b7f3847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a9a56826f3434db9457da3aa7edcf1be0bd6b1a6bbc2781f01575d0719d212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ab5418ade6a9acc86e41954fcee3bd23b70e985965f35c15ed673088fc3d131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4d62bb1f18785b7f7c4e35cdf2a26897f044897ccbb5367428acad3a099556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3511f79e640a5734a8b36d14ab6e597f86a050b78deddd496edeb393ae8c9ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93453d6b3cab2ade4a5f86fe65226a30d1816ff8ceaf8088e9c841cd67235135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6067477af418e4aee22f539ce6f5888949f9425e90331ac958d998801d8cbad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bef868da781e2b5c3e22e503e86eea483d2287adb71c899666fe9d4c10e5261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7651764e980c6aa2eeeefc692789864ffb240d00b5bd6963276d6806c10f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e018e0cc340a76de240e96e28742380035c34009fb3945e16aa85e615eb7a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c38e1061d2cbbaf16902ad9074719faf1865477dfdf55f1aeae93cf1736694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85c5b80650aa4a030c6358bb99e37f9fdd73620cbb229d0def4152a2d3e9e727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd2c98fd40d9f08bf507d26066bb5cb524a901ff72c14907ee4d1fd8ae772e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b172f6962f152575dd92b9f6ec8e02db22cf807192550aca44f893cb3ddeff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b02ac4e16edc835b7862f72217928de4d1de80e885941e0c7cdc600a0442259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28cd4052d1def994c84a4abe2c485ca8800b067b731c723bc063e603236a69ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af049cbb2d322c6cde08a0f85878de3f7f365156cad167e4a117503401d5028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e576f8b9e5c59f0e4232b076e596158fb937755b93f1f0a6ee68569ff97e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db6ede5db291283a10465ccba8237aea5859936a806f150755fa3f7e3792264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af40539fdea3185c72ecbd6e6aa16a5a3fe466acde660cdca75854cbfa3f5f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4bb64621dab9a5fa64ab33f306ff7175874202eee03af0d3ae7ab5e0a5163ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `989d66a6ea55984a9c95edfdc7654a31cf622456cd9f82833a501003e6a150c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b118bb1c90cdace8489e6ad929acafe4c9700e1b262b8cfd0bacb279a47293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a34827ad5a99505129b71bca89fcb04275c52fb859af22636c01e999859e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428de4ced08de6297f4fa1f34112228aa561a59d1a87c5b4e9bb60620b3320c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b8c42524342ee7a99d8d9c901a57d6e38647ca0942983d8a789c5b4c8731907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71465cb38616350c06eac5b952000bc3a93011f38e15ea95e5ef290967f2ca0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eba4a74cdc37e14c764a0299d23ef30dd2bab8c469f8d5fee41e10327a0524d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eaf2baf51745e3c6b2116f3eff9f60c3bccad47b7edb4815963dd87d7d2b048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c709f106256a9457a93b3f77fb9cd63e74672c22715d4756566f7c66bf9e1ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fef66a62f0369a93baa1adf5420bf2b3e39bf4887192549d4b69dbe8150d4df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d985be77efe28aab74e27adee4012ea7ab6d12f7c90e07d2c23999cb7b956c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc185fc75bc41cceb5e2d0a5d19bb5d52185005d33a1fa61d2f4612bf5c5a7d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f180b73a55e2f27a6f0cb1a197ed0fabb6045ea86c4101d81e5c598bc8a10484`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `323de6e1b49f8a54026256d97748b4050bb26ecea0850d08d83a988a5052d4ef`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e04934e9cb99387ba6e4fabae727a058bb00dd9a55d814ac0741b5c2e11549ea`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcd50d152201e3095e831107d5f3b529f82e7c7f4f7a08ce4a2a26215c0a434b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ffc627c01935f49cef8bcf97bb3ed7efacf66fc26cfe5fb35622e4a5c0227c2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8272f8aecc667a94d01a3d70bcdde7d77098980f5ce49c976f0957604f7769e5`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3d39c3fe0af9080eab1a4422497a1973eb69db0754f2b1883b28cbbb66e671e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3eb619937c849c29314188cda08a089f82068e6cd466b7bdf9667f012681ea1d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2211646d6f6cf0fc6f1d507a91d5d0195cf9031abe1336f421d3eb67c5a9b20e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b21d7abe7d833a4a13e644d8ce918a85d5fddfed9922c4dca5a484f4977726`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c34d8805e90937c335435adae2b825a649d8b10792cc49e2a66c03ae083e48ab`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2e642958bd1051d4ed54171e6561f15802f26c1c888a6ce729b6a145c8ba2ed`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `519e9132ebeb089729542735706317ea57d29d082c62f8fdfb440806c72d421a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe54f5eb9cd2e661d76b9d33fdbd81c59931a92d446415bcee4ec10da63c0fdf`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5df76c504471b5043dac70aba4c11dfb299ff7596c91af5a10d6f83a1182712`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35af7b8360d80a5678a9b4086e0f3e87d5349d68d85111b8ba9076fd4494d941`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49179be198db3d1b1c93d7ffe931bc2e55d58427c112379eed88ff2f5dd3dc85`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a53bf2bc227300ba9e6b87375771edf4d8db64fd708a01d15a7662ec6bade39`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3eaee5203ccb43462a73cddd81378ec6a1f2ba0db4eb1491d31dc15f3e456c34`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f1f614346fb130ca752e4f5cfb96f859a69cab7287d8f5a63a829165c69420e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd1588a0ea6b8a669a0dc0191ffa280d7385ef05262aa036aad665dc88499bc3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2af1570061b11bf41e1a97f28716c82d87fb0de107091ed3b45b5f002dd3c0aa`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c584d097cf1d1f3c7d955a5f42622eaf7a90eb2e4369e018f3b89ec66cf19ae9`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97ebecc3a25a138803766136ecb9541f2d65dc79183ea7054521bacb8f40ec21`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4c840334f3ae6093cfe2b7737dc35221810fa512bad1154b8995e62dfff189a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6979addf3ac482e973ee9ac7f1e34eeb0d554b3976f8cd041a6807d382501f3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b3667fc2d2ce1fc854fccc7fac75d9c100002db9fc1739ea952a2887dff5774`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7535dd9fb0d3cae61d2a7f7c45d0e15145d51cce9d5e1b6712564c0f59e6365c`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `994d061772e1f27d4c1f3d51558523a5e4294839f30d5c75fbedf4afe572e9eb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e7e2d5c8a706c55c29c0b18f584f97d0772e15a3dcefcdbe75dd32447ef7fcb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff9d5680608d8f6196940650b49003509656877f837880c9ac4db00ce9ca5f8d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d97b17663173e4a8d5d916b295259d2b8d4c1f0dcc915ab8ccf705154aff8292`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc69aa699dfe4e672ac52180514aa39fcb45386ed447ef4538cbc50db16d26df`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68c37bc61261a4007ee7d124cf1b0802e887b39736b6adab359adb493e3e2ba2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46f15cb11ba0ca845e4a7da006c6c446f8f4b3b2d5c51e0469f8588f13d25ff6`.

Go returns the stored error interface field, so a typed nil remains a non-nil interface and two different errors with the same text retain their identities. Reading the field through a nil receiver causes a runtime nil-pointer panic. Lean treats the error value as opaque and proves that return exactly selects the field, independently of the function and number fields. The nil receiver maps to a panic outcome. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L251-L262)

Go 1.27.0 and Lean agreed on 14 boundary cases and 60,000 samples with seeds 17, 2718, and 65537 on darwin/arm64. The Go driver checks comparable error values directly, including nil, a typed nil and distinct equal-message errors, and checks the runtime panic type and text for a nil receiver. Run `go run difftest/strconv/numerror-unwrap/check.go` after building the registered Lean driver.

The shared control passed six fixtures. Collapsing the typed nil to a nil interface failed one, and canonicalizing equal-message errors failed one. Run `go run coverage/packages/strconv/controls/QuoteUnwrap/main.go`. [Reviewer control](controls/QuoteUnwrap/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
