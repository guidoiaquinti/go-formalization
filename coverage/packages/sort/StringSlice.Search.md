# Independent review of `sort.StringSlice.Search`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `cfce127b9bfda0b5c291f31bcfcbf9e05adc767f0dd14e50a468ddaef9cf559a`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/StringSliceSearch.lean) · [Comparison](../../../difftest/sort/stringslice-search/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b464266f424bf5dd1751deadb81e5871d3c1f9ac000e3ffe0372935905b116c2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `46a1bdf29ce43b013674b0c6fe89d90db43d5cce814a2ec34e4992d4c54a3de6`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0471547d8c7f0526cd82e7d2264d9e8f0f531c4a118cb729df4db32b1547d68f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f9a286824bd15db9cde6479d4fc8d59e7a0027a68f69ccbd401b47591d12f8e6`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16fe07917024bd6c8cbf7e48e6d7fb9c6588473616fb16dbe805d1c19c925d21`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0303d83184ec9626bf0b73696bf7d627e0cace1ed6af4e65f042fd635bf42ef`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f1ee03277086275903b5aca34c90c047365d08dc08790b2b9226d567db162639`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dd9e7d56cd78e4bae2d8c598c44a8af1dd7b6e99f0049549c0156bf4b6338c94`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3732506b9e206c95ee95b2c507fff6a0054c4b129cc43930e176e9c6334e6e90`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d7020e0b08fd5db47baa844e2c1f302095971bd7553b5a1ad4175ed4000342dc`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d028619d9e8b18288fe8d7b8a243a9587ea95d0f0ef66bb01d857d91459408a6`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `510dbb4b8dfbdf0388c9d3148a867ac7931b921af720fd1f7d6ad1e433cbc688`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d7c222edef20f4e6c50031ca98bb27254b2ce791dc035b5cbd5e80c380d835c3`.

The method delegates to SearchStrings and uses inclusive bytewise ordering. Strict comparison failed three reviewer fixtures and length ordering failed one.

Pinned Go 1.27.0 and Lean agreed on 8 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d65129eb2c847c0be72d641fd8b691e1105d49b153b4ba79b43a216d14449c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cb6ac6178cd47ed15dedc4e50671e372963ef286c5e0e7e343fbed7ff22055e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d508abef66bd2ec869ce125eaad595902abebfdcb1da4a08eeee07ed67fb66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9577092d4042dce72c2b72c1cf8deb0ae3db652736363fcbc7d7beacfe4adb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec4803d9db0bf6c5b5190e9cc2f529ce8b2aaf0bddc4b7e7d07a217283438a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98dc69a108feb99a6edfcebcc9b42952c4d9294db7c25260629ea6d691bfe4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dcd09e5fd1bd67f17f47f16d186a71a47b62ed27b4fd607b3a0d6a266defc49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c74b287b3e2d2d33c3b158461726f952dd25376dd227829948e5f7a40ee65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1831801f546e5596c9a204ecd269dfbb191dd97181311669f60ddcc51aa458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d45b72128a36f01e751cc20802c8aabf6866ec74a78b547f4a8eb599ec5728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a3d6123a19f52dbf1c8821a46730d08237af017ed855aae10fd2f8d963d68e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1bcec2c0bf380a482a505527d14927bf74223179e4b00172c81219e8382da6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bbcee7431b105b3768cfacc4ab300492222678012c913a2dedba619918412e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f399a803bf61a8bb97092b00297f9281e2868fb61454562e73d5546a2deb975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2857037d4c4bedebfcaf9fdcd473cdc934d3fc6ad29441736ccad423feea8dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52a6bb4501fcae7b753067409f075542b944e0e16c70b30389397c804a99bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e62c998213ce6c83ec8e0e6d433642b3e586641071ee970eac717f52885f240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2fe33a3cb911de1b29d8caee7d121d8a0423256840fd01b1010176a4d094f39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `548cb4316cbba550f438dd11c9d3626e401f6bc15f854e9b4091a541245db153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71476daf6bd1632f40925546f88dc468ce5aaf64ba32492455e3227b1a8c7807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f413cbc530b0901fd514d351ff5c179a21a06fac010069ac0e39cbb59bad778a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efc30deeecd4a7724a7b1d3481d132a28b7556d69932458b07d621b70bace98e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `151fbad2d79122b58f1b999d3a89898b08a05639e6186a4599033e733e6e32ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c59af1d5dfc72b4a979242c3b0466e24094faec4fa8c3b601102bbac3e23d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b8b5050d3fc25d8c4c2c059ed17df7b3bc041fce6cc765a755c1c8e938b12f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86edff0a516616a31755b1a3addf6a199ce1bb6ceb1b8d48b64d456ef13c8629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f323d2b455a667f33ae0bc4231e5d4ae97eefe5ba0ec7f77061d3b3ce6e955d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20ea2ece10fabf330b593e4638f0096132cbdaf02647ff630e7dfa07feb0983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `babee11b5d5efcb85ad360d535f420d4133dfdb93b9618449c41b0208dcd00c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a4fcf2aa1918b58516d96dbf4661e3be2dae43f7a912209b1e6ee67637383cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea7d61fdbc4d917d10ddf902ba12f3a8b41fd4ee962305cf75f454b14d27851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa088b7a01351378fbb0bbf313c430999f11b8743c0823ee837b4138c1cb80a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca4df633deb691f235413b45697994b9f6ffce6606906215612587f50881913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f526e49d97640282cb8ba0a17fdbc8d0c204e2b523e21b9ca10842d315bde392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08eea5fc51598fcec7adc18ec30cd7e3ce6586d92f001f280efeb9c76411007d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0680f0396b0f88d360434a5c6c1d2fc5d6a452a1d6fe9246a13fa26e162acfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2773062bf1a14efc4b7423e91eb74c23bc8e242d4657c8dc2776b6241a26d23c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a71b58f50dfc8b34e6d251ab40b5d8aff5473ab8471be49ae1f29dff9c7f6815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94929480de0cb24f02ce76cf00c985dcf8fcfe85ceeaddcaa0eb65da1b312319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a567ad9557c477bd0e871eac27dfbfee02885cf0db068acea12978b27b14d805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af3939f895a9c7c8288faef791b46d8aa3c50d6226860ad3f1ccc06beba8d82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550bfd47ea91b503d0749e86461db77455930edbaade9aaef19dd187db896665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4a36836699ce0887b33dbd2b4bb7ba7477de764432d5107066f95afa5e527d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91e177a497c79bdfc9a4dbe3c58be72cb3ad75ac61fb2b2a5807e7083c4a3387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c298bb476ab873325f774ef96aac30ea79a1f2b204d33322a906d7b3ff1a41ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbff36dc3e89890810c01899e412a2b8df4bd3d688f78c8f1223f6f500ba0ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead2fcc6cf9ef29c4bcb392d0a74333253f98ab5b87de6e8a29f128bb1d733c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d407b4d3fcb8d2105f3913ffb8e4f3ef87d949e5e4fc7e91f82851658298e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d04f875731857196c350feebb27fba54d56d21610dadda6353577591976826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `193a068f954363e2c00c4aeb78d11d469c817cabb6b79194c4bbfcf4ab04d072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a756671217e9725ace3a4e6abc44eaeb663f1097893c62786b1a42c7f0e6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73a84ab8ba192a4a3534b2203cee3270704743ea6ebd068ba63501475de6b1c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d52bbc1903f974d1e4f7bd4e801bacf3fee3d10fe241eb61542e2ac93a1da24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05ee6fa292106c9825618b6692f22a2a4f0cc5bdf7a21038707ca7bd59a833c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8fadeb0af0cd8442bb5158684e9a3e5e3b814c28fde67d2d2f64bcbee6dbba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0abe7309cd298224c67e800a7b752ed68d59ed1766e728634aef43300fdf7cf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b7f3badc01e893b992fdcd32836d06eaec21db25b545ade04728f1e2554c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8b6039986b67ac991e289334a8c7480841d477be7d21629717bfb51c4aa3d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17db6a5acbda2e6cd1caafe45f4a4327bd3658bfefd559b650204e17b744cb04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceee50596140a29f772204cf2552011568972d215b31de28056e2d434e5dc337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1b594861f3110ea414251115439e65754980c6a43795d760dfd5e1d879aa6e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0ce07d121270e745b81def18cc4dfddfd937c5d398f90a4e12dbd7a71b9d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e62ede33553188f266756e563e5b906908130d390d70eba27debb82cb09512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09c7ee04f5b7ca2d6f03a98e9e0eea7a1c3d025b7c3677ef3ecbe84cc6625d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b06ec45af63702cca44658c595be4336f41179a6a9689a85d9773a8bac4b70a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df6bfc5590cb48a0dd72390a6e27a0fade9682d391a5aba92559b616473d057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be67abda205cf6ce88bcf9297dd32b99aeb16fe70a1152251d6208ecfc3678d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fddc7054412101c32f46abcfb357ba0e2e1d5ee4d2b7de55687d5d6309c7475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97434c35f2e13386d782a4d552e345918902a844e0566b6bec6003d99363248c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1273fab2ebc5332bf1e60c7b0b330e9309d9675f2ac6de574d5967fd033a12fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79bba63e2cba07ed9b304b7d0790b30694813003e2a447addf193f7ec18e0f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca6cab65b94b72ccaa1b714c976c46e223960c19b571c0a0aa21e1517aab18c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a13b3902771c333c48c8bf764ca47247ebf9d71a8133d0955b04a01f02c1440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e92b81bafbd397732a53796518575233da2a2b3bda90864d2bddc791fe9f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e960e7ed6f98dd9ae60d0fc49e177b77c6376d461c5f80909b42d5f81a53a6b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4af5f2101525d84d903055160dc55c50749041809b4d10c1975dadc76f4c0f70`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `691be08ced5bb45cefcd25d56dc3d5634fce59c604dd83cac418c61fa75cd9ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e17e0e3896acb8315bb0a714d796fefdfe0beb092a87e4e37dcfcb366a7a3ca6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `528d41347dadb539030cfb6c143f73c2e42162a31d9f43cd40e8495395ed33bd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57f546c4474857f985c8e6347b707e6dc95239ed138c86137ac7293fcd54dda9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f11d8aced0d995724972f62d8d74df1ce4052b28d804cd0303b281880643e64c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `654202b0d0a385ed2ec2858139c64d83d2e2ef63a8b9c91aec9a1dad33b5f21e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d5cbad161029f6b500ff0d912b11ea0320a6482e00f0284d4f0877af8343438`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13f2911aef1a63346a0c882efbe26e899770b3ce62871bed3ada867db8921a97`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39e5454f3a32a2ed824f46a64326480a0053da368d4fbdc408184b10045656e9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeef1b0d02c90da91ea7660c5d12ee4473938993ffeeb6e3c8cb9f261e9d48cb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8aae431ca699f9545e82c705b517e374fb37be5b95ef395eef4fadadaeae734`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12466a8b5e26d3ed7100471a2444ddfb67695b8f9d78b9c63a414e121307a160`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70e9486397946b6ce0208378366e5337d03eb133d9df1892f385c6eee8f50eba`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83c0f74b465978c92e2acf5224f5ec55d17e94c01f9bbccb53e16196aae05b0a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1db5540d8860207bc459b357659d42f1fe6f65ad608957cec6ac76e0a8665883`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe6ab56705510055a2a2dca7bff14798a82b58deddbd7ea5f2884fd1d3148b80`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d980e4cc084f0cbea6f13d250bd45c863eabd241efa4c2e644df7ddca8f8c3fa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1626aa9e77b3c89cd5846936f4df8b59a2dbad64328733a46a87f25d6f2488a7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1275b5076bcfda5c6ea27bb156365acd25a8923f3f0159dc44777782f9e5c55`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f9c3c0208337d9b1a6a4bf5a4fd716d0bec4d241626102e0ef2475513d49ba7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67c4e47ac45944884f84d603bf01a4953f9bcc73d804c41c8d4b357107d88f91`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea8791516893bc3d4eab2d6f5e81fd90312bfa3589c381ae21171d21e0d2a895`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `591b3defd95f2ec004d8a620032d78cee7bc140e35a9bbea7384f5cde96bddb4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae405b6acacfaf1ca5e6b895673d6d948e526ec71dc9dab9f52085dd754303a7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `583b61c0dbcdc6b707adf3ad419172f528fa21bd3a71b6f909facca03820fca1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3f84cd146f17e5e0ee30d8ba42c884b5a96246cd6eb5dabd1ea10cd9c07fa8c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c866a50c2039dcea222673b29ec3e7e7ec935a6c650ecd03b405793c3fe491e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca6ef8189b3a7bc5b68f60470de6c92b82d3ee1a0cffadc31b18c4c3c0a2372c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a13d0c73278e2a0ba23c244b97fa5abcab7217c44cc37046b77b6b91395ef4e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81bb4b933538c82cdde51534c7dd6c679b35f998d6c75a694edcfdfa93fbd15f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d8f3b4aec891b57c5be2b3a83f28df252fe9f75d168887011c100b71ff5c386`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1165f930f461b01aec4352f6fbfd9ad1f7d94a62be66cb667c8bbee4b2874fd7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbdeb63a554d580cdcc47d00ca06eea1521395c8923bc394bcb7981bbfa24b25`.

The method delegates to the corresponding search wrapper. The Lean theorem proves that the method model returns the partition index, or the slice length if no element qualifies. The predicate uses Go bytewise lexicographic order, including invalid UTF-8. A bytewise ascending receiver partitions it. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L149-L150) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L135-L141) · [Lean model](../../../lean/GoLean/Sort/StringSliceSearch.lean)

On Go 1.27.0 darwin/arm64, the direct method call and Lean agreed with a linear scan on 8 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Go passed all six independent fixtures. Strict comparison failed three fixtures and comparing lengths failed one. [Differential comparison](../../../difftest/sort/stringslice-search/check.go) · [Reviewer control](controls/SliceSearch/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/SliceSearch/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 8 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/StringSliceSearch.lean) · [Comparison](../../../difftest/sort/stringslice-search/check.go) · [Control](../../../coverage/packages/sort/controls/SliceSearch/main.go)

Previous evidence SHA-256 `fa3acf2106a720f7fce8df42cc1329a802b50745b1d83fd76bd46ce5fb65d227`.

Previous evidence digest `b656277a5a6cb01a5897e1780e95fb1a282527472f7016520b702dd4e1b62652`.
