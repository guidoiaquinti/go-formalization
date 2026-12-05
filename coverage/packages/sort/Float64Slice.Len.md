# Independent review of `sort.Float64Slice.Len`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The proof gives the exact valid subslice width. Native controls exercise empty and nil cases as well as subslices whose backing capacity exceeds their length.

Evidence SHA-256: `5bc9cef87ad289a0d14e1457e1417d2085546a65d55cc9963e780d0de9fc0679`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Float64SliceLen.lean) · [Comparison](../../../difftest/sort/float64slicelen/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7fa0b612930aecb7a908d679bc15f58ec95e022f3796badf7f54b0da5573e5ac`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd326873dd8dca5e7baccfa51058d53a3f5ce6f36806a68932b3ca5f2bcd3868`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ac30e24e2f182389d04373bc229cbaf0a94bdd3788482774bfe294a96d767c9`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5556ff88f028d9a78f9942db007286b7623cc33bd10ae148bb4262a2c69ccfdc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `96e921bc2ff2045d58625d2806da612291f2248e2edcc5e1ae6fa81096761c2a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1d33f8d8e7c83f455006ef4c847cc1eb87d7ae72982627345fd2863322ccc19c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6cdd184d1e069e29df3145ab26df4eebbaa6b59a159c6dcc1569acfe1db73bf9`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `551177c00108ab2031be4c943bfb90eac23b3115227f4945c78972ad54f02865`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `eae3540c5048a06518bd9d1d102f317c3cfaadaaa4564df1a88f013e89c05fed`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `84729261709f6f0489e2cb38322215c6b5dd7dcacf2b9d58c94c7539383b9ec2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `577b44c20eaf9bf4e82d556e256068baff6bb52c586674ef6d22b3cb845609a7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f7122734b4e1879d944b7f626167d9191b9a1bd17edf2a8792ad9e3f0edd2cbb`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0f7630bd19324c199d009bd7ef53afb5d368f2e31adebc718694b7aed9294ab5`.

Go uses the visible slice length. The Lean subslice theorem covers valid bounds, and returning capacity failed three fixtures.

Pinned Go 1.27.0 and Lean agreed for 7 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285e5b5b02f3a489154a3ee9ae7008f45aad09d32a34e00de8de19333a670492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c55f609279d07ca4346421ada344aafc777e349546951fc1fa1b9fe62ee75772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c2c1eb2e899945f58120fc9c3de0a6522d992763cc6d9d4dd66c1b0e6df8477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9133f9000edf797b7759499262b9069578f1b93b8eaac60a47608d36afd00d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51e6c21519c2df406f7bfcae4af950d84a3366460cd8341aba237d18a307e434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae747a8b6e70da5ddb0c94c815a735a1c72af96b86a9e20d557f5a56c5003147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f8badc068764121354889fb7425409666affc1f29f4dfe2d4c846a647dd25e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4892ab15ee37b07fc6cd81d4432d8d6300217096d174874db3d67dabedb1d71f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19e5ce47302e1e5492073e289b054285cd1e29ceec77bf64aabd197447778415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba8c85e299e358bfe41b09cef37aff29e72d492f1ef679a8ffb59cd5217e691e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2152a794a7a13a10e396085f620ee07e0b1152c85fa264fd4ae64c29e58c490a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec94c28353cc87f9d5a0899466d30a30f76d5998d36515ff33d121d78fd85a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa572c71258632699e843b0515013559ecce510a66387553d42c93d2a9e2702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b76894b8a24b5db0e73e18e2d6b9f37603442be9164526e6668c24adb71a8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863149391b9c670cf065077ed43108e6f67d7833403ed74bcb1756799da47b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c936d7cfe32c67bfcf67d0644328039e1b30bc17b825a5471bfa42b3b653ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228f217418a7f9452cadc096365b77accea6a51e7409dc441bf9981263320fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e7814f5787a2d3372a7f42c1c49de7cfefa56c4ca1e92b3701ecd43da4c1848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc5b0ecff5d4c6ff25af21b360c5555427b56e79c28fec8ab469613864b48d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d3262288c515d878b91e62567ab8a4fdf4d2964ae4d48990ea5d8c6ba8d0c13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d2f7809bc6f31e9637f4e36e21782843ae4b899fb3412d1c0a80bff4aa80bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea30491f0d3cb63008ec5605e9778ed2c11d4c328e9357041951af03f518984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f297c620b3cb3bf3be1e01a52e8d03936cf0993dba034baa64cd400efe547d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b668dcf1757c3502bf53854d235b9208bb5fe6b31f2cfc15191df4c711a376f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275443f07fe771f3ddaa8bdfd97d35d1ecf1218a40678eec0d7c6356bb01b024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc66884341ad67d2c2332c62805093cf0b520c1cf22f4fbaec2683a6371574b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b12cf0a2d90ba410ef11f9b766aa536f2a89948b132f2f82b372dbf1c801a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8808fdbee56ea7ee5c8fc16899d173f674b3926f6768da3dc7d24adf6df682ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17abbb7dd1f2a92a56a003e2f37a839e0803ca0776692235c7f0d2ca88f52b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f57aa29816e81595754be68a155f40a0d0fbc75993960aa5b02e5cfb6ad563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610d7a94a6531f7fffd6c245414249b9e67e05decb322c0d604cc7e24e73f54e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `880fe65f04b4512c7bb4bd21a30397c9c8f7debe03ea66d261f83162890cb902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a266dcb69e7af8901fab19c7d23d3f65a37df360e4b1bb0a921c7956176f68ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8255dfe1b7027aa5bbee7df146aec2c0ac6f135ab1df159484df193c8e872cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7828d533ff819838d926b7549d4f2ea6b15374af9c3042e6cf158680b9f74f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e001cdd1d572e371035c39df1cee61e19ece0eee8d49e7254e05382e70652bc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00f295549e0e9fc486679142a998e98552ca15e7a00b5dd73732dbefbe9e6cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0446423add2d97d96e036bfe72912220ad3259a65da624921a942f6d0a501cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2521f2c00fe51339b34d2574007b9ab21fd7ea7450c95fe0352f82dd082dc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d03aa4bc29db255750fb50fbaf3688b97590a4dbf868089c88e76d7ad239e0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb7d4f899217cd2da933802030cc379cced63be265320174283bebcac68434e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e81f96b17d025c0b8b5deed4cf08039eda53d1be537f89c90cf47bb51624481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c0a4ea8944a6d66566f1c08a4aeb5b58e2c1355892ea18fd058303a6e0bbf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e2549e72f2409c575ba65a66625d1a848553fc06e0df3fa6d7293d2f34dd9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbce42676a001cf257b30a4a06cc68ea6c6c27f308686c2878da7611158ee12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `335daa81225bce2d422637e5d989c157188f55d206838624f73e0a617448585d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6bb723d98ebba71d1c3556abf1dd803bc5ad65806824a85171d99cff75f58c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06a2521e9124da67b84f36751e336fc935a2354741695206d899d0ccf9351ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a258c8fd1172030e8fe950f7ead0a0952426966e31cba2216b5b7a734126df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e86a43048d49012a1d1d7b23d7c9bc724d946e8a3f05d822a88ed51fc5c8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60975506db1c012c8b2e1e2f024f32112e1161224fd63d8aa66f5766647eb5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c55d521602ca25186f0b64dd41dd08a0064036c6bda6931c1733e9846af4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a080ba7d058cb79e2bee632d7b9804ff241579613c75ba8a3322a3b5c27ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9d1cbfcd657b8321e98e934bbde4ed8c80da52bcb31824a5c85ad6fdf0e6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726a49955999c5930ae98cbf6ad383b8831cced59228d890f84d3dc7fcd8f819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e77d2074584b9b11cd664e4e5e94615079c3b22f82d9a7ac7a01367f007d3a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0fc78fd078c52f361efb9c8562b6716511ced32c212350963656fabacf7fe94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c453471e399500a6f71153fb20651ccff2d72ea103086eadba4a5898189bdd30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7359c075aecac196d31650aa68b66cc77f336c7d66c26defd17c8672da195bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01c8bbdb881874d7a9bf69cdedf9fc1033e50db30141c8e4eee1b746450f111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f32319b36828daa2e2503264fc4fa217732136866abe2fdd98ccab4e3bf7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a7cce92f969894c392a08b44ad5ed6d338a32562e436de82b28e34f73d9cab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1fe5db9c2fea18839741ab276a0d9582a5c8c94113c7fe0ff8f73439a165715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe4248da9c02a34403c107c5be605e96fb7e3af336aa99fa093ed657067ef57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7928c8d33a1a185039a1831a08717066f8ad187ff84627f54c01a83cffeca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1e656cf7d2d65fecbed1038855d606e33d3db139f8e6819f5418daf6e2dddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `438af60f8e74cc19eaaf3f34d6ccef1731bd840902ddafd740144c567e650501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635932ebe95cbf79228cdb3a3759385abd17c097373046fae3d2d7b353cebd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f695f1e1733c329cbd2d457fc20c6f36182205f28d09ace42f6bb91e1c68a2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d31723cf1c9cdf70af56e5f35a8963a75d0a9279485b01e67a3c0761b9ce42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca9ff6e04ce84a190ae80de8199344f945adbc4de8dbb71f6462b6faf52530a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b99f4332184703233f202cc153b31b30e285ab17ed9c26bf9b07c5764ad9ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc8aa12912fa9f2c2cf3d2a7d6c1ee295428847e90bdaa8382e79f7eeab1e360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce028d6433502993338e4e64f2b8e32da69ce300864565fb629fe9b645d94f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76baf15587778a2335603c971aa3da756e35a813b72ab486ea0888e97e7d731`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc25c5673d4c06e243d423317741bec1f1ac0248bb4c14e282cccbe52dbd681e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `967d52fbdc8065faa73e2f26f38e3aa3fffe29cb58e844d5df69abe4c121354f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4e3d4d2cffc802987f4a07dd8b75f4eb0a76b10d7b6acbd734d5dbfd1e2b0ed`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00fb70931f90c591b3a6c40e8058f568dc058aa0aa1d0000d14df411da0bb152`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2874974430f99c34f89049ec032229f12d5a0f4fcae317cfa6f7baf664bb019`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca7ab024a9c9651ec1d3cd7272a6185ac565457e46eb4f71d5c9b8a24bc39bbd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bd19872251a862badc7e34d98a3fd843750e4ffcfc357269e62e93ec68a5526`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8067c8e7102e13bf7841e682f5d0063a84b01a0befaee7dafc0dad482f4bc0f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `deebb535dcb798c89aa9292c25803f1241226b5ba2704848f29fa97660079521`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b05a6159237f70ec907205717330c19da483dc0e3623a0cae60c342c0776f2c9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe9af6ac951860b59efd248f36118796069f81b86ae6faefcb6a66eec1d9a859`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `477c076aa474a4d64ef472ed8d16bfced6e4aee55b8ec3d0e95397028318c7e4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d295d486a99976f02a202d3beb1ee6a9f958f4921952b484e320044db2c3ec20`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f17516ac1b9ed04681e7ce61369bb7baac103cb62c6664f32a33146d443c9c91`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd31864b7d079d5965f9af8a8f76108dde416b918a1f3f2b98f8d98cccbf10d3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `047bf9eed38ab45974ac87fd4e0e6c81eee672581198ef21852c76178a7f5b4a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d66c1f1199298c6d6395f99bcf0ee13789ee1e623df2c4869e2bfc898f6328aa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `461e78fc51af016d1c227169fde41dd2c08987223659c90f1ddbc299a09b5f18`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc10c1d01871e2d12358806d47df8b08c3203fa3ac31187bf94a7cb10b850bb3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ef217e5f5d5a596cd5f8cf2d8d2f89392e0179f76fa6dd41de7b6231c76771f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9a1fb76ab0cd052eb3304c284a4bd15ba57cdead2fd4241c66b5ad8ec10c0e3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e320d6206edf156f90495cc212311f6aa277a4e5f4664a8727acf5500306a94`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a456a9fda43f188da31036c5fa7f32bb13d7b169e62ee4b3b52a2ea1ec465db`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13d506e3e794b4ecc03e4e8dca02ffb811f842603a39a74fb29c48a202edfdee`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `365157aa366bcb7f72cac7e7088806d0361c128e4329348a37d1046443b99b57`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `813ddac3064fa06650315fbf0c65d452396fd9427085f5d00e8102036fb007f8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddcd38326e55f040a1e370ccce10ce97981857c91363a3a8950e40548f162943`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78813107fd8d459837b06cf90a5afa26e673b36f3145083b5181810215787176`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e604ff28afa0e9984bae9e1f01a57a63bc498d8e991312377c229617cc527be`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dae961b0df3f04fa6c69d6fd3a6c9da3514a0e96dcbcb8770fb57b9f498cdeb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9ba5b1852e4fd554b733b3e8abc22361854278d439e1f7a33990c31a10e71ef`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf5213f2d93542a8a5fc6eb411df15ffb0e8d6875288e711215a624c4d0efb10`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32d1bd18048c4dbc589d966117d3fa16d1778883bb982b18c1363d563b2a7d42`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dddd4c7fa39e7e52e7c0af18fa3bb1ff81bfd48f177605951174fae90798cbd6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36ee24ea52d32f0d57121209dbe67ed94f5cc5c3f3781e0b0fd07a7dc4ee9013`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11d2785b6a6b267ba5fcc52a39e588dc77ec9863bb016d07b2a6a11385e13ded`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db293ddfdfe528277e03640bc2d2d102ee384d4a8d54c9de5b9c2b0f7501529a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d14c3fecacbee75a04766a2b4721586425a8c3c873e7502dc2fe9e3e8fedbf53`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72744a63883e77161d074b2fb927a14e5b8dd06e412fcd9ab61f61e969f509d5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bede2bb27d1ac3972fbd8d21922550c98f92aa5e053e8d9590999b31a00d03ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `979700fb7fafbb5a101294f174736a874e64dd7778a96f7626c1086c2b0f79b1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc3bbc45eb16f2107485a6e10d739af02faaaeee9ca4a5230d6699c383d93d17`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d419725256a40a188d877a32eff506a4395946e9c041364faef76235fd69f780`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72710a6bf53792f52cfc32485ba8ae6e40d53880756d888dfb29df5dadd3da9f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d026aee6620b84ce32937ba295d797ad85bf687b23825b7554b4ef981dfc6db0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4e35f6fc3468fd523437607f5b529fb469834c7c6650aa2d72ff7847d0f4d5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2f1ac75135a254332a40a50065c3fecb367cf9df76ebf732492d40c429c7ef8`.

Go returns the visible slice length without reading any element. The Lean theorem proves that taking a valid list view returns the difference between its upper and lower bounds. The list stores arbitrary binary64 words. Nil and nonnil empty slices have the same length, while capacity and backing storage are outside the claim. The Go driver creates actual two-index subslices of backing lengths from 0 through 256, using positive infinity and words with NaN payloads as elements. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L132-L136) · [Lean model](../../../lean/GoLean/Sort/Float64SliceLen.lean) · [Differential comparison](../../../difftest/sort/float64slicelen/check.go)

Go 1.27.0 and Lean agreed on seven boundaries and 60,000 samples on darwin/arm64, with 20,000 each from seeds 17, 2718 and 65537. Go passed all six independent fixtures. Returning capacity failed three cases, including a nonnil empty view of a larger slice. [Reviewer control](controls/Float64Slice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Float64Slice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 7 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Float64SliceLen.lean) · [Comparison](../../../difftest/sort/float64slicelen/check.go) · [Control](../../../coverage/packages/sort/controls/Float64Slice/main.go)

Previous evidence SHA-256 `8c176eaab0522008184e64d513aa2e7cd333c55b778769691a09ad1b103cf192`.

Previous evidence digest `3b9bdbc4a5477aa6df343ef8813bf6bd8906a555b41688f7678e7db37946b615`.
