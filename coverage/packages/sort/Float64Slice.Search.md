# Independent review of `sort.Float64Slice.Search`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `76c56138a0010c5a9ee9f917c7b8ff16d2e01f3837b107b1fb14aa5743098080`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Float64SliceSearch.lean) · [Comparison](../../../difftest/sort/float64slice-search/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `567f3e42d631dff575c1ed2f71027d2ff169d0c40d504fdb66393ccacb3b7196`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `69b61c19d07ae01bef5d3b705b2497cfed44ab46f802414d655d93e6ad0f91e9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aba254c5641963b0768ebd27607d4d8f1012ce5da4befea78ac4fb0d82276f30`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f41263df643bac18e737bfc169586bac5efdcff47eacd6cd1012dab8ca6a7d8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `86228ce836b0c0ee5018a67830ca6ebe3bcf2153ebe67d48e60a3715c1501f96`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b687bc742ca683551c2f3bf55dbbe08a8bed1b411aadc3189f48e1a98b7311cf`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4300396b87943fe6468bde6ba2f5b6e79a351fcc959ad77d5a48046226d2e402`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cca8c267a182556218a9ca25aa44b618b812606e501857fcf5b766995acf177a`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b9216cbb71a63de9f2d1f28ed37d732632e86caa9032991539ef832540467a16`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `433d32b2862a50df1530122318cc924c70a50995bfd3f0411c3660c976be8b4f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `030bc69ead3e98dcc1e7836ce672ee949cabd1f5bc69e25eab568eab0eec0e5e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `120f75a492eb3b0dd6e9a13599ea73d0a48d4e4188e02daeb7ed10f96d58962f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `4a6306ba0f6b0d0d784ffd423db91efcb1154807ff594d3aa96f9017d91fed1b`.

The method delegates to SearchFloat64s, with a partition in the ordinary greater-or-equal predicate. A strict predicate failed four reviewer fixtures and using a NaN-first predicate failed one.

Pinned Go 1.27.0 and Lean agreed on 10 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc855772fbdf87512542b4cd90223dfc46c04ac96dedb5ab39d4bd7ded37aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b708123336e872a92e25aa6a78d916635e5dee25237ad528181b2e3d964af3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18bbffa2f680dcccc0ed7fdc81c7a853e604a9eb00fec3d299d52e2f9795364d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98260b549b1b1d7359c34f7ef621ef791a634817649b77273c13029c2f18512f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf2fed8e5e7c6a564b8679d10b0ea81234bf2eb9cff3c4a676215677dca9a07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44038bff3c97e744d48d12a475fb1e1b1e4ade29d7c52c6ba8d44b567ea191f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87b7a3cb2ef958430bb246684cba44d62162f50f6821fc9050ca861af571db20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f1ba7b6ceb833f33152efda78499f786d2dba521a28179e0a7d6e8d7bdc02e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dec33a49e08ef6c3942781d3f975d16b984a4eb7ac205fc2009190b791c07f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bff064a26f921394f3f20b3e2959fc8d9da5d225313e0b99270e05dfe1edf23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef43649b4b640f66204e155c676638e7c3c8f3b03700b8a21cfffaa5cccd16d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8633831f55ad0acc41487ce27a5e4bb5c0138762b3511ea9f1b3e95dbe6963a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba66c1980bf6bcc7b822d1954627c342d716816e16aa2647d4b0770251bfdaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf06f7a7136d5076e87de696573d71a084fe4928f0b623cfc42c5a6c9db1c1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec719951f1f1c3721b6cb6a232ced107371ff0bd8af961bc877d5903f0803884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb82999ffaa8468ec2c52a2561551f163d8f040ba6f0b2921f70cb763b3cc684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad130d709ee5ec3f3f1c927e2f5d8822ec73df7d56d86891635adf06b2e59bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a88067e9b4734f29d0479534469b64f56d32aa0bcb81981d7e6b6a335593ca4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a71966ba7f501f2a1b31f62016060777440efe158cdcbae190563614fe65366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b44f8a01a3c975a69ba6739ce9d40d3bb50199bd4624bb6977da326f11e5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4500a0af750e58e87a1d9ed902c4105c6b63f6716ecbdeb81aea536708548c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221dede5611e43bd724b93f0b792f4872b7c0b74bcd18e24535c070348dae86d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a376d1e510dc63b6d70955aaf23ffac4b46843dd1b5e2dade0d488059163e2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f113e50100bc1bb1cb2d46344e5d42d490d50acfc3f282d76b37a469b42f4f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6348c5e9e7c02d4a7e525f50f2a94d7f1b045ba1b142f52992754f66f95d82f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54367d65c2817333c96e660e20b00ff2f228aa250a49a9163afbdf0e8f6b5b80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fe3a7b4647ef4f26f86e5eb9321f04b034ab91d6d8ddd5a3c579352494096a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57dfedd16ed7bdaa78d4c14481e14fb4f4e9bda9742aad41f706ab98092e05a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4a82af89b4d8b26769804c2a09a74388d8d6276c9a5260db3861f2a2ca1501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1731357421a59368489bc2f45740ce55ab19cb23b264b63128a31c294a71f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3f136ca120c2e25f8628089a4d6b9e8394cb170ef13fc9977e16c3201674e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd23daf3a564a4a726eddbbdee54bdaf0a6df95f6ae88335106da53af20acdb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885446133a507bfc51fd0f7745130a67a83a84f59d936ac23944f5c04ee0c981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e1f73f34f511dca20443acd40ec76e9f4ad7288d59102b46d2daeee2c4b49c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5fbf0d015b7617676c1d2952272785d8165cc21662e7ae0b2b5351eca4f4f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526c32ddc132cdaad9ea361a40dcdcc7de11a82d26e714e68dc74634eb5b8df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8229c77ff8a01ced9d35be7946398b2d11eeb6e91cee6aca2adc768978044d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dd492b6a6349fed4c318780dfa2bbd30805ae1a2ba92bd244131224ed47dff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f0a7c92c0b5c0f753cae36afc1e4c7c957d36a24ddb1029c35e3adefd465e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f53802ad2ff277eaf81e117c8b19129037adf0b1deb049242b9106f7fef69b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be19a617ef13b6cb71f89c49a9e97894bfab2c37b4a2113009effd62eff08469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db6cd72432d95f3eaa722a3f104ca2997ac32d446dc660f3389a7044b68c165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03bd6d95a681052f3f33d553ad49e8556f713349b4fd2e01ff928fbaa3ca0dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b31c05af672aa35fa7f03856d9df95bed41ab68d3666a6c5c2a2966d02fd3926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ddae3c8e6d4e4a523d15b2f8b3cf56f974cd08fdcf9eb06c1e6c4b26324f754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd33b0a5f99b10f25c360c458c6cb35c71f972f3aef32de37612156f982301ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141df3221fd2c95332efb3ada548c40bb51750e7eababb162d9d207c23312671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a81fbf47435571c350cadc04c6a8b8cd1df512b3ff85cfb77f863dc94eb39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `282c7b73c17caa36b3bb0e10fda7cd0b620d297bc7b93c21745caa4346243323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e46928213c0c115b67c9a3db21189008811931ba73c370758dd52eaf091f0653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2710e7aa292c9477c79f230534c85f5ec91e03f74f688e1196dd630c55b76e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f08365c16c3197b1017809193cd9d74d57e0c09e3815c3ef1d39a8988c9f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0ed75fcbcfe1544efe07dfd591ef9b5a4bebc68aac892614789e32903d445e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d14001e88141a7bbd1b1266232958782b7da396b9f1f2776b54519139acb383f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a40aa611f688d290efca11cd8077d1c535e4993217843f099fe1f42649ad42e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35774f35bc49200d6f3dc99cee8132aa51aed8cbfb1c6e2059369a69b212dc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35912d115e6ec0790dfe5cd4a4809e1df043efb0794f9ebb13d2dc4d15f28475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c57b39cc8532ad67c1d39235cb630b5ed724683e678a50f3794e6f0f14e4c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50282b43218f64eab7434f3b182ae4c779fc541041c205f9308b8a46d041ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e23419faff8828e085f4ecada83f4084ae7277b2b225956455cbbc02bd33540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1aca89cc5e5a39ee7aa3ca636b0e23798f8cb426f51f5197a49c4bb11cad012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `453d1dadcd5c16dfcbb3d1f88582422c85ab5f5da73226d7a5b45109e3d18c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4215a41c4bd1f7c468db5e8706a9917752fb80e8a0727896e75b5a27b782f288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1da33c97281517ee61eb4e9ad8eebcdbf296c81572beebb3ce6e65b99298e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed3a412af6ce253b88a7e25c7c16a563618cab869c133197922b8ae4c6cc0ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07628695683ed50c0a9050da83de5828741601342fb10c878e6be26a1c01ecb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223951c01e93cc12988774512d53de1aea33e3390d4d5df6452830e8491b2317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b30f6ff0f240604fd914d9051e632ae9747f56f5fa6c6345dd07858676d10f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c599843a7c4de578f350bf7e3b2421ae09033e9d9366f518274cbb97fcb35241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8fa80b9e654c300f71d3925b3b4e8ffcfb2e3592b10628217607b6a134924f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebdefca46ab74cceae66b73234445aaacb463b4b8258f807ce1f2805374454f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b4c8bc83dd880bef336c544899abda2c4969ddd6e495ff28f2efa353dd02c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0072b2cea0f56f534f1979715389fbc6108064a2fbf7b847075c93aa3e31e396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935a4d8948ad922f4f6e395a5e9e13d0401e7c0380f334346f87c63adfed45f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c232d6c12bd3b7546e011e12495383ea50545ca4eaec410e8b8d74692a99c32`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0ea3d0b3dffc2ba95091d2fdef53b48b443e143245bcc206e141ab330af73ea`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdebfacf1525d353bb615ed869f2df7e77aeb528239f35f9b3f755c14d016fdb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8b47cc8fcae2f537b656bd855d85fe0de68804e3ee937b33d219b3104e078af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1b65c6635c944e3718698dc45b74262a1ac8e151d702f3038732aab70eac10e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfd7dcbb7aa488d1d56e629c5356d45b7480c3e843691237015b27b2cfb21330`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `337bca30f430d6f750212291fd61e922d174467a5efca30e87f76d751af8e7a5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d55258fed86a89520600b4212f7cfb2af2dbed484c189e6085de27bc700616c2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ed48d8cddef306bbf1f31946155b68af6ec26bd37301b2b8f413ad63f837bdd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44e6eae3876d16731d31aafdb0994692ceb02fed85eca16fe6de437048551330`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea6cb051bda523c82e2c054a609dfcc1e4cca9d8fc72f7df2f3488b4033f84a3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cd6b6d8e20f201327cd64f421aaf7485478a1f852ddfd295df497dc566190e9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `224cd49794695680a5d1c9d297b28512d4ea546df43e119f951e5556db9be3f2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90f5783453fc61e44e61239b0b8c1a9e8ca8ae2dc3fef9bc9ed80be53d84fe5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a606121c03432ff87103285cb3eb66e73a7babbe9975a4c75193003c5a9ba8e5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bb79b83ffadef8775dd053bf69e9af842b303c8c2df68c9b56324d1f467250a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `251b9cd0413b8b2fac3fb20c3871a1efb35cc1003da49cf48bda719104269f32`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58531f893036c614ecfa4e0ee6c820f5a9d7332db6de21a68d5c7669d33b9cc6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bd3cfe20447ac71fa6b521aed4bcd3c41cef49df94ab17965bcca5e16e9b10e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31eff08889fe5a377e1c54c4171d369587bb90f9a0d83a782de0211794f06459`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c773a82d799ff4a826e00fe36826c1c404b9df1ab7dc303d8e6b4b499a812d0c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99439219dfbfabf0eb49f629fe17adac6f133ec46df71c297e452b562b8bcbfa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ddce9fa23e21bef6f0a5578409c18f6d854357a924f6365b88022eb041308c4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93929b06a6ae2ef87a561eed13b0f282a5e00d8e65c9a75861e6f916bc5efe62`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ea77a7453d053477fc2831a3b031ab9cfc9a7f78098cc77818e57d8c37c742f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77831dce3120d3ef39671f060e685c8e98408f9d41e685a45d54a46350b194af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a55482d22dbeef71f88e6750b684cb7d92be05470bc46c1914f30b2e46c2590f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ad5e8688bd63217ea714b33a610b6d37d98b580d90e10261dcc23757277f983`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `426768dcab6f73e711da7ad5553c4417e8fad777c91fda683d040b71f691887a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c961f1b8ee2ffa8e0cf3129e91d5737179be50d2f040767d38afa611d75d4e47`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79526c0213de4ce0ac4304a842b7781e57c696b9d98952376b82d8028091d9ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07ffd2ea1318ab3323f91036302c80139bf0344296b53ae23dadddaf087f08ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f28ec40ea68c47d0f204a35e80933e679bb41127c68fc109832ddaceb44a64e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5e4b191a29d50b0e2cf068021407eb34bfa010477d64558fba56d1144059d78`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42707bf4ac12330e593f89c878602f5605ccaea08a1477f4d5ea772ac9408e90`.

The method delegates to the corresponding search wrapper. The Lean theorem proves that the method model returns the partition index, or the slice length if no element qualifies. The predicate is the binary64 ordered comparison, so a NaN element never qualifies and a NaN key gives the slice length. An ascending numeric suffix preceded by NaNs partitions the predicate. Signed zeros compare equal. The proof assumes the partition and the Go comparison exercises the cross-runtime float semantics. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L146-L147) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L127-L133) · [Lean model](../../../lean/GoLean/Sort/Float64SliceSearch.lean)

On Go 1.27.0 darwin/arm64, the direct method call and Lean agreed with a linear scan on 10 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Go passed all six independent fixtures. Strict comparison failed four fixtures and using a NaN-first total ordering for the search predicate failed one. [Differential comparison](../../../difftest/sort/float64slice-search/check.go) · [Reviewer control](controls/SliceSearch/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/SliceSearch/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 10 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Float64SliceSearch.lean) · [Comparison](../../../difftest/sort/float64slice-search/check.go) · [Control](../../../coverage/packages/sort/controls/SliceSearch/main.go)

Previous evidence SHA-256 `a1740f709cd2270ec36e8c71ed64dee69569e87cb757f18da9c0fd9a384b1c83`.

Previous evidence digest `efab2cb0bda7fc7beebf5496d95d8d848b2a8f537a31299359f7612117102ee8`.
