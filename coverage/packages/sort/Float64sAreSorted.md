# Independent review of `sort.Float64sAreSorted`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The adjacent-order theorem was checked against an all-pairs native reference, including empty inputs and the type-specific ordering cases.

Evidence SHA-256: `57b0ac3c864bdd85e09c3db5d1b71f5510f89264734e83216720c9e1c92e30a3`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Float64sAreSorted.lean) · [Comparison](../../../difftest/sort/float64s-are-sorted/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9fb7a0543ab1f3c1d333cb93805fc52183c732883e2801be4424a9ae367daeff`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6c99108fe5224bba845b20597ba0e7835a5bea069c9fc6a7d68b9190c50a8c63`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b2f21b9d3f89ab504247cff03cb1d73302cfb032caa903821c9f5d4865f1595`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a61a40614049e8b21058e9830efa4cb1aa48d92fe5b332cbb9b727a129523d77`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e5bc53bb59caae907471c682038f1ea5e16a9c6408abccf56f271393b333ab8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c167625bf92c6a4c3654d1c2f9bced023a1cd23bc0ef25431275dfcaaa0780ca`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `79e500d9dc250dba7404aaf420739c54259229401c4a14f6a97a43a987916fb1`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9183a359f6ddf0eafd65d83017e5b87250bf72f172a324f24dd56b13398cf21e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `dfcfac21db76b5329866623d0a0600e266c4388e10473bb596195a1dcf585fce`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f8cb4963c33d70ae0cddc98250166d0f07d6f904036e07cdb288ca4a788aa6ad`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `179704fa3aa4c744a6ba80242afa3cbf63c841fd4e62e5cbec6d09e86830524d`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1d12c412541160f7cd54ce0393a78716804102f84321a8859354dad4f1590f46`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `eff7f8520e4968df4ec0a27e6a2f50dc3fa2d3df6ec8ad719a91188ff543f2bc`.

The pinned wrapper delegates to slices.IsSorted, which scans for an adjacent inversion. The independent all-pairs oracle checks the same result for the modeled order. Adjacent NaNs belong to the same first ordering class.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff709c1f1894dbb2901ba0dbaad27b24af6e16f908c2ce698f9680a55960a92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32fa609af45e1b467187fbc39faa17701e8a1a721d26dc735bdba3b8031b24d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9425685af39563115069d2b8bb8193ae3ee1bf8e7e6ef6624404c8b6b872dd9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d30c57af95a0a04d4216468219936f7a0dea91ad5064bd576a45b4b6ba3e6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50091dc17687ae393090e4e8499f1f4a450d081656c8cf08c32a0439a27f1be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56472e71150909917f0ec2ff7e6830064a2fa2a3b88b5d327452c6aad8bd1db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557b1759e82ff349093b80487dd5bd6700823b2cfb2fe54c9876ef1a19d1c130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827c14366fb0611a59c843e4ca318725e998a85179d4fa100d4b0d2c78bbb390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c08e336ac9a4d043f7e3bdbd4dc164eda287e9ceab1393064eab10a2252f65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec58a84be988f672dd3bab93836b65e88e2c4d6864b1ab502a7f79dc29d06355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c046f3cb4fb9255c502ad29571250724bfbdf8b784cf5e474169ad0cb0a6a799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661c51fd673346b8c1076a8bd2529024d572aa9fdaf5ad788d9780da34197661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ddbec1a678ad26d579303509f80a37ea15bd18c7e5b3f5cbdee2e7cd874d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7dbe9bc26ff9b1a9141e1a8fb68f92174064ea7c552c0aa188681b8d97c0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed080956cf7bb535ca96f63a34ed2b14c09ae812a56a8ca5538fc8579cfe4a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `552884f8ef0342f39bbf962446a6b6b56862cd33c78a47335972097b5978714a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe36ef89c5f7aa38abd1bc27841f206254ffb9246ef5e32321b7adc482aa4484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af83ede8f9a882751a29c496ccfbf3f23959546942020ca140476fc6784114ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0b64a49e2dfec53eb23664fc9f0f519b322ec353f0c207223f03540a4b4bcd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214248d7d161be9977e79faf808495d65b9d235a88aa245503781e4c1f09844a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5996c27f8300250075c8bf2e78d3c577cac232e3240e1547abe6e4ec5e06f4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2d44acc237d9799a4901da23838cfe6b27c70c4321dee201802c162fae6708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358828de83140d62d9107788733fcfa2d408de93ef0fa89d95b70c0a2979727d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188c6015613174c315ce258e809b33141570c3a9f0d6880d3af3c4a1b3fea567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a460e9fa7b12578d9b023dcc14f709ab1426a25963f1b898252ad66d7730c1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a0a1fb3bd0d3cd858ec41cf472a9d2f5f52b506b49ab359cf9a6de930a9712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `193ab2f1caf3bc14ba2bc73e5ffbcdb6d8173c4fc5bc772b1f8a19b091f4dc39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3621311885c985bd665e03599d5afc250b5c3933e70c107c4235cc2a34bf038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d25ad8bcdb4ee9f3420da5f944b79457136cdb3092c0f496a2a12d7a8d43a1aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fdf100ea0bb130cb50ab5f9c64293761ffdb322cd0818de4a80d80f938bd3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db86c08a579eb74105f2152dca7e29db653b2d1cef4dec2d7ec46905df7f433e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59b196939078f4f5383b508b47ed76deed1a4203b082df7c41c05f82db439b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd7469f775f5ededf4c534f61a3f1b4868870cd481e470783c6a9349d626215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8391a16cdee96c1fea9f5be9926dfb499105fe6128927ecc59b982549158d411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04879df3fc9a64e70ae969161dcf6c2a0d38a2f9e817ca40628940d5d415963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56254d94ad5066c050a94504bc3a4ecfbc5621ab2b29e0130b91bf11d5992d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cda1d0adeb116147419d58ee7a8791b261b9c4c3b1921dff687a36d41f301217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c46af30596adcf0d7b00acd52f96caee07f4821257b0752405bbae02209700b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59e1f6b1f8fc54bf0d53774710ce8593bd8af7077a16301d90f3e413b073ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b33f4a21c05a0eee7e656eb88a2f6197f4cdf7ab65da9304028048ef36faf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95562e8d13190f6a608158604603e83491870f9802d604466dc7ca9da9f1c3e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d7ef0f9cead3958d07538a71c623e00add5a64340094b7990f1c55d7ab16a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39564eaf05305046fe6d4d64a42600a40c1468df3b572156cb86d33744f4a42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31415e7c53e2e11ab07671ab7606d398f07581d3f01914e48b667a2b12879a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `058e0e7a03764059fdf0f1b2eb9099b8b7c37dbee0efadc91e4f361299d09a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2be1e0014cd17a0ccb62ddac405a54dc70c097d08f4c7d5c8455285ed54674b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466189d7c5ab6748719614cdecab416479864bff9ed73c08f140f1a389f3f0a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff1ade70f7c5080e318f5fb603ce735c58f8c8f5cacdbb7629ee01f31f4ce76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d366d6ba9ed892156c4ec72779059add578e83b98c56f4e4f4dda45bff92576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af302f115cf16bd9d35a643279e565ce49164d1a734f5fd5feee6b027d98094e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4741d2d408135dd60378a408cce98c3296e3076d50d20014b345b2a66a81f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b64c5812635a96aed72051863d2b7e49a1cdef10e28d9efdf32242e4df656f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef53eee1f71d40badb3a3039af2e96f6b8dc82130b5a68d0653b8d58632d232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c4b34dc34831793343024c0ebaa70780932eef0627cb515c0145429b3972ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb1280ee4c87b766aa747d4824ad60fbd61a836060504b14b31ebafc7dc0f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d8716a3e20231d19abd9b0e30c27a01e9fa3c81195b261ff4dadb0e9d91fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15681826bee3bbf51d144f53ed07aa741ea3e4e7be247427dc0ad376aae320a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca278a0d168c3742df901f57e883826c3a787451834581fc8be12309158581f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff702532c504ae030a8def9f9be1eb7b4fff80abc07eb4d72331d2705a556b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474a7985934ffd0856a12f39f39cad58c2d64afb18f4efff5fe54fe6d9b2bb0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ebeba44036909adc33ec43e7563767393e29ed018c9839de8fe072bda295ed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6b119b301b91ab163da44f30d840f5246ed2e2b9cec6d6863c91646207937c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a68161be10100888a34fc97c165b1c0f2efc446f400cffe005fc322f27b06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `332b8fb6ce71924313a3aab603ff493234562c85195607f3da5f8804dcb2e68f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a04623bf9eba17667b3e704f5cba9350517f1e7c816bd4f4916d7670f506172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00127de8aac2f6eb9b89ada5a0b0f3109760305534ddc914f75b51afcc45b896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872dc978731ce2e86e8d5ef788db6e84b6997651bdcdb0f74c4c20b5e72d5d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc06e10d4a678cfed5f2dbca5a87494f06a62b2354b70fa94daa96f3f5820c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `016642e09ff2b137f6c7ae1e60dc2cc0da5445c50f673c3f65f342109dd1e3eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9a1f622cf99ccd024cafe0a063baa625f290410272fc5a79760d098788aa26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `809ed8a18cfcc3fe56759328bded07f3d0f425195d4e0097eaefa4297a95fdd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eff7aa0e400a1d7a9419c8132df4f08f03a3b42799691e4c3a685298703d003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b8efc30548d02d6c6a9743456ead3da2ba443edba944069f25f3f34bd9ec29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a65b964817246db6da02b4ceff59f33fce08ac16dbd08c379aebcf23fb067b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b109c6a27d4c5a8985266cfc4eed645b2caa8af1fc4b79763293791231f1be74`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f08b8b639e7050beabcb704f681c822d3a54de7667b94cb9d7f121fb78e8490a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf624180524f6a57bdbd7862ebcc9045d595a28559cd038016dc8e538f91949a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaf2dd6c9617543883496611f9f3940ab56591127d9363a9a6af136c5fcdfd2b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3717936fe5c28638f0e004bd0248b08a54f65d23da3ec0b9b48eb91d354c2e12`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33cf7a5b490294f2cf10357063f9f5b1509ed06b4f8e1cd66bd2598d3a011681`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a651b1254014ef9a71ee4edad22ff0dfb99175ae0ce9ec14f93ffbdd966a87aa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fc2dab0cff21da23861160d9e8fdf5852894852aee699eec9782ef58b2d1664`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f0c4981ffce36158f51376be2ff3d04148149a86d29ec530a94f80fafa03168`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0dc98020cccb612404f2d4e3f2e3de887267b1bca60f2b82f1a36a538efdd23`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c6fda3289bf25de3144eea6f4bcb26d14b78935f10511024e7a24747a8a52ab`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1daaec7f705e8089073c99b15e73dc32a989add29ce877f74150e67c51fbe4f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2c54571d9ddabcf532b57ca7a92b645b3f2ea305964b2ecbcb75172bb79886b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `932b6c2ce411d4cbe0aae8b66d9195925bfd7bbd4c1b7bc4aad70f50d5c4229f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9bc05953ad8a541f12b76f0e3474ca77bb24640a829f6786e3e178edfc3fef6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63084f34bbf84814c040edfa76b9e780ea42e2218b2cd65ecdff5018c32d0fcd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4d1559ad57ff9d2c21cfc9d4a7176b964a219a1c64b2bf7bde9bde8ef8dd5bd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6401a68b0c7ec102c2cbf3efff0674b5eaddc75a9003983da034b36e4a6c18c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `160b243e04b4b9b6d6f500499de57d8690d43d7684becebbc3cded6f6f67060f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e28733e323be90edb5ca8e7839edf426e954da13656bb7c90212c16cbe6e3879`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b8661ece1c1fa78b3916b148cc9d61660ab85b1e5c8b67c7c5c414deb38777a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd639dcb129365f508fe514461fbb686c5fef3840aeb4a8141c5c093104bd43e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98a87b06530add74b0528033ea6a8bff20bc379ec0b4d7bbfe8ca8fa19a4b525`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bcf41fed101729dee5b8191927839b2e5cf6043c66d6ac261c132885ef3b1a3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71c1a751555ff373d09c568b0fefe92afda79e7fcc139920351b653e7d7ce35d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9357e878dbbb55eb2266c1f3c9a912d1e2f893384d80ebdde7ac61ea471b56c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa5d31b0dc399fda22a17747a3232557ab589b06cbc19f531ebcd67003ec4222`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `613432cd6ceaa393885e2da5f89e3cf4839d107c3cc176024ebef9c130bf6019`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c70e255b1b01ff0829c1192f5c5ca8f7e02f27253b6cb99206cabafeff38edc3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `730e048dce9926cd4d631d93326ad71f87a84c9736b86b9dc98b5b853677a819`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17110731b47acf83d7124b8dba56baa32ed0bc70f897f36ec30ace572ff8a398`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15d2f1f075b9eab776f6e5056d150bc3cf0e07e47c669e851130a1d06f5235f4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2087730048499343e55a6776204edad4ff5d47205e2e68e35683245d18306215`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5bb1b0e047597aa18e22db8d6055804600b7eeb683c8e30ce1854e80efadcb6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bff395bfa2b1dffb0c1a30689ca4d202d0bb229301f597f7eed615f1c492c137`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9745d81f9c4aed9c16a57faeb7f5719169f9608da2fc01c7d165d9f2df4d80ee`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b31bb7d6313b25d7d8dd3fde8fdeb1c25ff1662ae106d92b52888d12908be3b0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de3794cec11eda57bb8db194e003b92b6c028c09a64e8042efe109ab40a48435`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f215ae3c0a12807697d79e6430228bd9197dfb8703b3e9f0f69b2bea797f23c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dab31b6352c6f4740e07e9002e057ac93358b2e77cdb36ecbc0403cfb1601b0e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `faf7be3cd9b3303ef7b55c0065ca838d6c25d616dcd753c900c5d53004c7256e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cc2a1146dcf392e1f3b26cc84a7f75b3d330f6d33372ca4e7e426a2695b7c1f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a20d77e99e10422d4b3fb65236a3897a15a9ab0a09f68a716b191c4edda04d03`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4a8e51cc6e1d64ca278f497e6457d91970ed15c014a0ffd9657b67f1004dc6f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ef242eb31215d434df6353aa0cbfb69a769e699e2850951a2ea91a077188ea0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d69d3834d18f7344c76205847effd89e6c04bd6fae4fc96eefbb3584e7df4e2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e270fb95819f58c4703434a047ddb864ae88cc6215c82a3e137496792e2da66a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cf332ee89f2a917d6292d87aaabf516e8206157960b7d149285bffb8163e6c5`.

Go delegates to the reverse adjacent scan in `slices.IsSorted`. The float64 specialization of `cmp.Less` orders all NaNs before numbers, treats NaNs as equivalent to one another for ordering, and compares the remaining values in ascending order. The Lean theorem characterizes the absence of adjacent inversions using Float primitives. By transitivity, the Go oracle checks the same condition by examining every ordered pair. Correspondence of Go and Lean comparisons is tested on binary64 bit patterns. [Pinned Go wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L188-L192) · [Pinned scan](https://github.com/golang/go/blob/go1.27.0/src/slices/sort.go#L41-L49) · [Pinned comparison](https://github.com/golang/go/blob/go1.27.0/src/cmp/cmp.go#L21-L31) · [Lean model](../../../lean/GoLean/Sort/Float64sAreSorted.lean)

Go 1.27.0 and Lean agreed on nine boundaries and 60,000 samples on darwin/arm64, with seeds 17, 2718 and 65537. The boundaries include a leading block of distinct NaNs, a misplaced NaN, signed zeros, infinities and subnormals. Go passed all six independent fixtures. Omitting NaN ordering missed a NaN after a number, and rejecting adjacent NaNs failed two legal sequences. [Differential comparison](../../../difftest/sort/float64s-are-sorted/check.go) · [Reviewer control](controls/Float64Slice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Float64Slice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Float64sAreSorted.lean) · [Comparison](../../../difftest/sort/float64s-are-sorted/check.go) · [Control](../../../coverage/packages/sort/controls/Float64Slice/main.go)

Previous evidence SHA-256 `def5e6c76b72f5e5af0f6d274eb3637bfe7593c7c0f01fcb6e53fb55aac28f90`.

Previous evidence digest `2fb272dfaefba0080c1785dbf7062f461520acbc0aff2ac2f6aa6e3ad27ac240`.
