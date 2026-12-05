# Independent review of `math.Max`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Max.lean) · [Comparison](../../../difftest/math/max/check.go)

Evidence SHA-256: `93dad9ce9bfa44def28067c94c76824dba9a895b166649baa8996a04d1dcc986`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06b583d1efd473139a4ab759d5c786ed2c03af5960f04cd0317eba13ef72fe36`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c91aa246b59e73a4610d9108c453b9f5bd00725cacdd9a748f6050316f12b173`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d029ae9ba4634756b1dc0f5173d9e088871b3c76c643bac48527af059d0ca973`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `41c0829d023b99a642d7a42042f62388c1ce91a0b977fae463cc1f94e613f58c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a93f3ddf496b4462cfa65ef9e296ccddc5fdf6ecbc609f816658949da55241f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `96c8f897f029f745e542e7cf95f8ef24caf5a6d3db398cf77fe62a1fa0b0de04`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8e1856f69a1e827079508148d9e273731e50b8252802d9e59adac4efe6a200cd`.

I independently replayed 576 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree. Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed within the recorded scope. The compiler-intrinsics-disabled comparison also passed. The registered control passed its distinguishing fixtures. Previous digest `e97f5be92c00f6fd8ac144b7a83677e626ebb767b6c1c9487b17268cbc5143ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6577f6fb283e4119049af7aeb5cbec851b06884525997433263b41355765a354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d37dc7334ba9845e92123778cf7bd5ff750f9a96a2e1eb778f116556960fe40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401ea0f2f5ca8ddc10668fe56559ff2faf4332d6be98e6a7cc13f77ab7b1e47f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c2c595f86ca13301efd38de334593660a24ec836c9498afe8919e841f1ef56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39e5337b6f52bb63eb1973b01755cedeac43781b212b8578d85f5de208a4bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3255b8c8f93edd603f61261ac4fb0c2656c81f8abbde4bac871375c102ef6703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af53665a8e0d4577faf91854ed3e9ddc370d6ba83eeda62adce0b49bedeae0f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef24911ea387ff0715849cdb9620dc3383761eaa2e38c573559a3fc62cc86e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af08e66590be1b320fa2ea53b5fc6eb1b8b5d75f924d5a66421886073af7fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9a6c49f61e1c53df074d3e6485aa58e3138e669746e4ba89c9e21dd11d2799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed58f4ce67cf7de7ec308f99e7d25739cd64316b59de5b274f24e7a1e76cbcf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ed0cc8e6afdc6be4bf6b2361a326564cfaa727379a2197f2ed39b123b214fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a935dd8bb4806978ae3e0ed4090278e51bf9efa4aa46afc3a7969f4a4d40e75b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44de1c205feebfcf2faf7fc45c2e89f86a2b0f8b7b41ac437e3933b4831b58b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2593d0f747428bccae622c028698d5a646e9b19a365a5760614316db74da2e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659ef6cfdc816f6041a0ac165bba90e9d60e390e577ee94dd6b8ef37dc9a79e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bce16b58253b4cdd91f3c37bf333193370384e17d50c78ce8fc31125a45c030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6d6d3fb4f9022a522a42e6bc91d8dcc0dfb7b3242c31fc82c93b0b68c2de20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6adcce54a92398f9db00d57d8a7e6105f700090b7a1ec345c9ce4a34ebf389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9316d64a1eee2b7548f82b0cc6c59deb0901859d6d76699ceb947baa88145dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d86d9e38a1dba62c6bf4452dd00117543c7d538ef7530477c636f4a489e12b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec64a9d823107da6fceeb9312dfecb28384aa3778b97d6d21c9072e9db6127fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6deaf004e837eb2f5f0612e26e9d2864d611b0dccf3f1ec482d561e308004cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7affcd1f46116e0e2c28bf4bf2bd6baaf4e11ba7d1739bca0c441c89a1da4947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b14d3a1aa03dcaa722b52a87e43ca4ef87d8d01d52bf7d1223a57c26755ae7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b1abbf493fcd52e21244b40932922081108a2686b77bdff16b7a4299f3cf49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a3bf897a61c53ccfb8681ecd9f9bc7214acad2eaf618b956bf86f3db144736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa940afff76bb510979bc152c558071c80e717e6b5a5c487a97da94fb6932a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dbb526a24c8564b562ec7ac1a311763c1b2b213d7c54259e04e4057dd671eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a272bdb1c525eb00f74410090d7da560a543f65ccfc912ffae014857b9632f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd7132f05db30feed36d22333dae1094a2da9000cf20c8d04e5f190ec1c39c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a75bdfc53fb8ee83699d84ee2e3349c1b40704dfd04d0eb486bef3fd494c0c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072ca0ccdae4754407d64992c75ae42a751b89c2ab0b8804b4df956b9b6ddfdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c256ad00fb1fa3a9e978a85abe131ac8e6a11404f3e294cda69fed05de142a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b03f80c70522d0e5335590a0537a9379ad7eb692300b401a3ffd4a98ea3788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b6d9de1e13a1c56696400feb678c836fc1b74c3780a9d09e1414f2d2616cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424dc47c086623604b123e93cb1b079be8dcf4808cee5467de6509fcb4dea5b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff200b4f58bb12368720e7a2e5e4989d07e2732665c85e994113636f1e27d45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1299a00530a1d1800aeaf323d7105146288a559abadaf423e90c92fbd5ded01a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91d1309d8cb5cb422aeb87a1a7666957aac29c36333473f311a6bc5e1c8c9de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acea37ff6bae0ec64f2f040738f71b5083af0f1b9c75974d46ab34ff0508d72c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab679abca1626f87fb9b86b093fe63cff5341df20f2f0956f0510a55d04cda8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc6828b1589485647d9ec24218c529e7818393601935db269c80e3a5a32368c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdf05a7dc21409b731c4cd2dcc81f8f446681801a70da225770107fe22f3911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `070b9880768b2fe7bd2e295a13746d3550d4c217e349929ef15c217293d2de4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710e21be909eaacc49756913be09882e81cae83edd043b0b4992702f4447dbe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd9cadced95d833873aa9f6fdee08c6e7a63c4758091c894f18322d6aa0109f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a848dcaed44fd9631d0e7a145faaeccf8bcb7753c934d1c838cc207ef68c1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9f3620655315bd65f96a77a891d611a8a77e5911bcf16ef9c7a979e0685e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `373578692e74e3ad52d47b0bdda223718cf677067a74cd20eef0f90598ae59aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac6e4eab6d584845483f5626f723c3968c89a19f8e786071093d375047a7157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc775fb6353cb8ef36be1fe1a22ffb9ec415cf2f76afaf2e7318c17fd250b4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a05b8f0a9f5160d68349e1cb0684319fe312a470946a3ee4583aa34ccba95c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d6c4b2bf9f7bb92a7040e0114720946a2f943241908ed29727ab7de7d6a5c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8138fcdceb40a86f1c0619ae09dcbc4288737f2f8867c100385e03df16bc0746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7bab3352737e54e472d23f6e55d13e71dd81e02838ee921d094566f3266eca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b459c0cc61cfaa34d5f79318c737b63174f0ab64ad472baac74b06ffbbd8bcff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99696bfcc56c00b81ddd2d8a63898cbd4763e694d11cc129622aa38e4bf4380e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90b9baa06f486b1ad3fcd327b9eee00cb5e72fb0ce4b2876135df37fc1d9f44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d8bcee78b4b0b00e886fc4bac49fed5b7960fcb169b706e6b662b855abb3f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881ec3a3bca8c582863c4d6efeb06e03478aa1269d2ff1b250f949b2e65f4ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4596f385acf75fbde45701a9dde65711fd103645e5156b98652202abc2e30a02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc9dc3bee4cb4203860394a4fe9c64546796f0877cb92aefce88b8f84a908940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d2f262e197d1cc98bee45bc3b62a2748b12106649172f429a4ab55ef05582b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1bb6f71b710d11df412c03b3e25c8a74c6e96425a62604077e5ad259aeecbb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6afbe713c574e62d8d03a6702b9f1c6f6ebaf088c2496c6d50da3ea0d5bb208d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a97275c257ba904b31153748b2d6a198bb5d5f90f726236f422ce38fcba219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f296e375dd76d2244634f1f7da4609ebd2ea7f78e16540005a688172e4f314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88693000c960802afb48583aceac5e31ded4cab019d7f51b12d18e302e5a69c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5afc50ae52cd013c9dd8c7dca12e6d6cb124231f6a60b922a52ea20a6fdc7330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbd94827a6637df512ab754b8566b2e3061a06bef2985bcd0521c9068260436f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7628ae56889245e793d64f4d10ee2bdf1acfc14c0c1b23c5be74a860965be81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b30ed6bc19398c515142bc30968e0844f3fc9a733c6255cc5ed8eac8a1cff8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7f7738a18d261d60080ed85af15fd7d7851aab13f9446e9051b0997bed177a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccd214fed52920ea92f02848d96a0f68352c5295c6c1499f1d683e33cf303794`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8832e418df2bf4993d66cb3ed1aabdd93206c9e40abfeffb0315819193f53d3f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `972891a4d809151e0bbb7a6bd480bde68b72f5aa9ed8753a24464bbd1eac636b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47a653c23acd3ae426d0c61032f1b737589a6849ac7ed5d2b4c5f6c8f3afc528`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5d4e32fae475118cb5c1c8bf047c0b535461554e7f02bbe44348842c86c9ec2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `113c5e0af1845141a7eddd4edaf754839265ce0a8d1088d9286eeebe915d5622`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae8e99f24a31bf907eba80a7d3ab2274ec6d7f7913baa1f50030bb5112b5c1d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85572161e91c60c8adfbdcb3ff9b3c30b234a11270b002352daf0ccb5beb5b22`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cf99d0b97d1e77fd48e7a62d8eeda1c7d9ce6721669dfc6745662175bf48a86`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54627bd0459daa1d1e117e759f61948383a35c076645892fefcdbd50708e44ec`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7255b5548864ba489b25e9637b0ba98c5668dd6daf529d4958274b0ce6b4f44e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81e35a37b35f8017c25aeee727fc9b1a22f93f1ce947db3e4ac965c55626fd9b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86fc2499be82a6d102ff54e2c3f091df2fcdd6e3cd2c977db78042429c1ec2b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e0bc12c26544ac8b126969385e60c9f283722cb51970b9fd28bb9e02fc42843`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c813b547b33fe1bd45f044cb0493ea502eafd425cef4565789bf334cc850b7bb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71684dc1d2261ab16c1b67cc0caa4079434caa0a1bce86a9ff9d683ee6daf8c5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2957686b0e828a40b929042d595b39f8634ea543072abcaaee9b46e9fb425418`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dd6921832328ece1b581ccf3d40f6af30d4228f939a1568b5f0d199f20f9f25`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e077077cbf0fe92afa3b448391d6a8407f1397bf7289b7d85b96afe5d1d04892`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be6dafbb4a1d1a2b136f22801bef76360b3062f7e53b0d9ded26dfc1915b6a6c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03cd5194475461a5caaec03b0cf3d4b5fe16a1a6a69a25cd24134e69700f51a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `befeb9511d6a5667de69f008e64908f7b60a010687078c8360c81270599ee32a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `664f2949273b6860b6e4401c0373b7f58092eef2d4c0d52dcce67c8e5919e6b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69bbccc95f35201743ddfbfb771e10fa710a930416b9da70112e7a8b641aea0b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e09964dab080f632e22bec632026ac207ab2e685cb47ac380c233740a5a2fddd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08a4e050788b2a0800107340e540eb76b02db41f871271466d6cd5d2b66a6c0a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `989bfddc8199be47fcc80eaa904cbad2248d7cf5ea4f4501dba4217b32dbbc6b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `444f6f90d4c02dbb333229a18a76fe2ea554cbe3ec8ea5357aac62fb64252c97`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c046f85513ca86bc068244032af0778c7d61bc09333d1d785b9f4f8bde6b0955`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f2b342b82d1a25e1b59e370d3676eec016a059c6b5cb61fd50217cc92e524b3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba489ea273956e70a3dae8f885d81f031122a289ab0925e499408281180af7f1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5cce03bbdb2c272ebb4f3e0abaa8bcc15b0417f6d153e1b9eb35d6fe36018a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `688ac068709ed2975ae1a69b331469584b173df9445cd7ef2ecd5f49f69ca7c9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e53c2d546b581f3cf064e3e3d1d64a1fdff0823b0e78e8406f37e77bcbca8f18`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c46295f0da876ac7739ed987fd770431eaa54392ae416e1f9eef0eb12b1a503a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `76fc0c6887a6fed2a7e22500644600e48e6d06bf5be3fdf8f236dbd99ce6aec9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d64df715b9a1bef43b5bc0f768791790cb5bc48d0b2a79b22e08a9fa272ee518`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `62dc1344dcb892690fc57666c3767b5297476f699898c56c95a156d0b5020ecf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd047043e1ee2aaebb5ef7a83020cf8cc05096a264eb619a5ace1d1383888800`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b6fddb50e4aa4cfa55d73821dc2f2005cc2ba6550a3810058d07fb91b96b2766`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `600758a22bcbbe6abcc319440595052dd0adc2bba52a83b2a8908199f054e0d7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b1d0fbcf1ff05f516fd73201cecabcb1a0eb4b4ab22a70a7229d6a7a0584b49d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ddfae42e63d4c24f4964421e86b09a7c781bc803ac1fb6747cba0f136c17d44`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f18df7838ea0e386e6de90af0c9ab8a797347e410b26670690496ac3e074d6ce`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5b5fc28cd9ea0be601d898f55f23de1dfe35ec8cac6ab3fc000a91a88caef8d5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2cd986471be855804d3e9fb244db3c4415e451fbafd05b1bc893e08008dd1297`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `04bc2436a7d530930614e11d801ac9df426d858972a3581acb09af23d3e5621b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1d4b76f73b37586c81cd97f49970ccca0a60b74d4e61a90b076f89f88caaddda`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b5341cc832d6a91655caf475674d65f281c815ad188986a5dd6e874edf34663a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4bc6919c1968c336d85e524a52e1a0a9a283dca866183b3a2b5a5d4e78618812`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `79775303af3667ff26284a5a4378ab0c527bda341a88c9510567fb61d2f8a5ae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9e09fc4a0c9b96f94ac3920664988c4e604f489196d832b892f541a49a5e9987`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `55dc7699c10b2a97ed9663fc320a842caab80e4637680eed00d86194fbb2bc6b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `510aca105ad743fd69158a938046bc04231d6cfea355aa89b073ecb847a07d6e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `083c8ab8a98b264f0220387c0409bf5e694ba421fa209d9dde1e9cdead3fed77`.

On 2026-11-26, a separate Codex reviewer checked positive-infinity precedence, NaN behavior, signed-zero handling and comparison order in pinned Go. The theorem proves the generic result using an unsigned binary64 order key. The native comparison checks exact non-NaN result words and classifies NaNs. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/dim.go#L27-L73)

Go and Lean agreed on 60,576 pairs per compilation mode on Go 1.27.0, darwin/arm64, including 576 boundaries and samples with seeds 17, 2718 and 65537. The independent control checked eight pairs. Go passed all eight. Giving NaN precedence over positive infinity failed twice. Returning the first operand on equality failed for negative zero followed by positive zero. [Reviewer program](controls/Max/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Max/main.go
```
