# Independent review of `sort.IntSlice.Len`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The proof gives the exact valid subslice width. Native controls exercise empty and nil cases as well as subslices whose backing capacity exceeds their length.

Evidence SHA-256: `fbfe8a53e9c48bb1ee327cb9a8e15883864480b1a47cbaec7e7943462bd8ff1d`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IntSliceLen.lean) · [Comparison](../../../difftest/sort/intslicelen/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `82a243864fec8979b6eb647271f7840d0c74ebdcb5af6191305ab19fb39ecd06`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `174f45dea1f18a137fc3032fd2cea85b99c682ff171a83f220f36bf565c23ebc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3766a7bdd8e3ad09f3e666afdcccae4adf5a681217d8e0f8fb1d84471e76e01b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7ebf6bdcd15d03c59ba43c24c8836618d9600ff0d50eebc6e7f456ede0867e0`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6a364481e148f165462e53339e6625b433687bc04a47ff07ba4b408cc7e8da6f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c8d807aafc393a9eef5931f289aa784c0bf7323f21f389b609d66617f6e2915`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f94837b27996d698132244b4a926eb92a2c2114c986b118f3026364cc3c55c97`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2c8254a875d7fc52d2ace71d2499a70a626b27ac61a5486b67bcae72cd765b40`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b46c94e39e5d0f0cc0e04dacc26bfc9b23a41113e35d66bf67e93e76f763add4`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3b2a9f32470eda5950b9e389794acd801362c30d1b4704aaf04c174c6ddb49d3`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6c5ee1e32b547819446c1269b736295758e1065c2ce1398e928e7203cdf95245`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `03191396dd0d25bd99817bdcdc05b9abbc2720804314f66dcdf8c055a94702cf`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e3730e3cb167229c620afe95768df6f3bec757550f2cd2ccfd5e3f71f0f629b5`.

Go uses the visible slice length. The Lean subslice theorem covers valid bounds, and returning capacity failed three fixtures.

Pinned Go 1.27.0 and Lean agreed for 7 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb24997cb14ea4cb6960d13d8b5430c21f26e7ad44219490cf2620731b4a068f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `229f6b4e44e6df7f99fcf5f4f391a371482df828842a85876274db986b0d33bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e6e993f38469155ee90011bca3b7df61b8a8b56229a00feac0e262f0408606e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a27b8eea4d59e18a6841e87177b64ab7816520e08d83a532fb4e7f067fb374ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751a8721c97985ab7a6d261626dc1597592c5ab30c4c7dee4220d71f25cca396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c804d73513337e319bd4164bb7f8bd3c0db11099fde3552cd01469a4ebe189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f404113103619a89bcb59fe9a903b5a8e21fa86ef5831170b119838efaaa3ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cb2c91a04e9821ed21a4871d3a9f46aa94da851d0d6f93b7bbc12afb278e0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35c4d9ffad483b8ed0a86a12d3eedcf1b1e448c3b223456650ae97ea1af8b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76289e1d8ba670e9579e9b5eb9fec29bc83120e4a8d879a0fb9623013bd0fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7c9cb4ddef4cb8b556c2df762ad54c48b06768035cfcdd15e49db97157472a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792dd02052c3e8e7225adb96a1307ef833245b5220e72545efec263fe9d4b377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da4ebc3912fe327292dc4425053ef8e0912c2536e4467f06edc7d2c61f30717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78c382d1b7db0f61fea27fad1a6466006e2b63e049480e4b64ae33809b1b7d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a354fc207fb5843f1f3c665f2f5f1e241ad7a9b8c269d3c54a31a760c0528678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d09fbada388397cce83fb8c7f08080968ba55276a4414e2f87e0c05209049c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dfa3d027ffa60581c1bc7615ae5ab2534d83fc46db6eda1a43a030f38f2aba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f722f4ba95b7f160403c1d3de1623b7621cb2f8e70a5a7ef3516ee4dd463e0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b8c745141d0d40ed1b261652d353027773501a7a34a45b67ebea2718af81da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490a411bdf50ebc1ebea58932a6828a93a9ed6e41a16c9cca07df9dddc77b5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a222af20cd24131288b1753a25169c13c1d3ab7e990fb35d43147397842b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68aa816da7a4982aa7f3f5942ad75c9ad8cf35f9837ac96d670740dc04297898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82bb2a8cbd103e1e9de78f02371889da9971f4ba3ede649d69d5f1a6c34a845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b92b1d3dbca0b956883616867e355c4f3f25c61223e57332de7d06a0172976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba408690912c4569d664c1d2dcb81a6c2d88989ef1a75370405170afe5ad1fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510ec90bdf98751ce4cf7cc7e96c4f21e96eea3f3e1a383a60979537ad68dfd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90022b88627538012f0299c33d20ac413655f9e62351da507a6b6c919a4cbe27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f57dadd753a130405263d6a55a2e64c72def533ea6fcf4b8c730a2073aa2bb51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bafcfeedd9c691c61fbf8b12feec435df4183e4d3c289de5c9ff5b6faba83ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8293b551be5d4e3ad82538e840699e9cdb7c250df31d12b0e3da3edb51a83d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc9a2968fa694ffd632d1fbc3747e2005e7f793cf87b42a791917231dbde4a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dee8836699cc94e1bdc593d52d6807f02b8a5c05e66acbd904ddd144bd06cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b23f6735f7dea97ccd886a99912e3235ce7da92b85cf7f02f5313262d717b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2fadc3b1682a144854622a060004842f00cf79c9133f3ca44ac00b0e67d8bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa8a0cd2db46fa71fa75941fdb1b71dfd8de3b607b5629999f2d498d93ead34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa3c10f1861dd6e913dfbffbe10a48ea78f14f9a9bdc633aa4cc1924cf55bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4623045d5c50ff1a98ea75ccacda76fa5547fa4174a48e6015a89963cdf11db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988b965b6cf1d365a09fdabe94483b2016a0e85c713175c4f63fb0203bd44633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81afdb7201bf880e3504bc039b00b5a1eba4e5eb1e197d7dd6d48b107387aa82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b66177af40e3b32a708316d374cffbad77ee55cf104e8983e69510cec43f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ecc2a5a2317e303748256c54279c290cad8769d06f8942f034a611a86b91da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38781ce77585d1585a4b60a5d0ad13075918265d8b022cdc58f5b9369fd2b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f9c66b36d08bbc8ef3e7ffbc5a8d361960d5a99ee794596477f11cf703264b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fce3db5abf4579549d20a35c611f578efd18eddf9270d1cd349543d8cab002eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c08ed32a20b7b2ca554dc6d262f56c8794b212f0a8f1f7f2160c591e8b2eed6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f2775bdca6360ab7a047abba3b9e43e58bde14c4b603f62bcc84f1c4e84037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e569e9feafd96901ad12b4e1f39c96f244e4a7681aaf21cd9aaa3cbfe6bb3767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84829f2eda00d4bd1de3b132fad5a02fcac15667baac8ba5712900757e401db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36123a5ded6757ef00e42b69d8727a6b351c01e01528644ea9db42f064f6b12f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5aeeb29de04fec81e591daf677d8ddf670311d7dc27e376369e3b4913a113ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d41b3e47f222bba1d7852e1439a465e120c6ca27c18bd7f0c22c633c7e3686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25de078b4fd0fc22376d119d3d9c2c318c69c4c41081786e83bb2e4727f281ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1e33f47de5f6dbce8b3c8b7403d05da18d79cb58ad4734b15a3376496c9f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a617d4513ea426a9c6eac3026bd16b6bbdd6c59e90e33142182c8b562edbfef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5adbf585cecb7309dc37e8f6bf7e9f271317a9eca8e6cf3adfd9219f2363b315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d37969a42ac61f42d1eb1f92d1ec8abad6ceb8637f405a806ddc567894ad7f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10e0d78e76b349193b17da36208e60bde2182bb5d033ee30e83b87d195fea972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324507857d69624fbeb7c82a830b80bfd87d82f17270e2455c95ef290a64af58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d565a3863c8580a990fb8a1f93ee932754d66b24cbae42a6903f7acb8cc79e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b38451893dff10db6c365b68a7703af425768145d78a332e67f4ec09800864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `354704025202238d5aa18fc44f06f85bed0d5546836c828903b7cd66ebf07ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eccb764764ebe872f755c90389ab493709b800d9c27eb4b40380419624df6d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a252c9845a619071f99e9d524f63204bd5a74e72b46a8c14ea693c2c0dbb3814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c76264da079f646470555e3538a95c6fbacbadf31dd62199d2a847c09dc6f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f15b7f99e8beba4d2767459af8994e5b508e625101c8bf0911178ef7ef862394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a051bc615711a152a6d27c3009d449b3d7255dacbbeaec03ae46d9691694a32e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c6a49f9a24dafd180fa9a4c514df11d9cc20c192728b99452861a6a1329bd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce99d7034d4fef229a89a1626d99f28f3f30d2668c851abdc2efd8c92eda608d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f73c8b3a70154f1e5cca8d603bcd82f88c792635a388a180736750d10149e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579bd5a6777495119f7ab5003eeeb9fc525f0d85adca7b94f3fee57bd95ada9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4200027f1a98913484e22d20d08117cc2b7e0d63bf4b171e06a744aa3880dc6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2199755f1c282ef3730c854e37ab429b034e0da62517752eb5e4944d510523f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa71e79bc3b6f25dd5866af5a5c7275a171f209b5d9b4bc5148815e3fd557769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d01144c0c4075e34c2c852d863deb18eced42d4060fbf216646e77b3ac4aaa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d878209960688bf1b9887d50eb77d73b4799b0535280669485ec3dca8d51fb5f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1968b225a7d18c1117e152ac9dc0bd8d0907d14f7cba24c647dafd735a60659c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51bfd285e4cf4fcdb6d1077eb8d350addccbc1db906a1bc8b3f8a7c5d1736d22`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82bc769c13c36521d57f91465686fe411b1defd43cc501aeb9f275f9846448a3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01b56f80289e19a9693f94b40772ff929910f36fccc896b0c91c3e1101a82f33`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9294b240a3671366c377c948a9678792c1332540054c209bbbb56258ef3222c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93f506bd4829149e6bc5d93f3f3bb81a25de3cc1e681fb130d1f6f74efd0f26e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c6fe8c0362fd9c0e194b563e5689fd61e75eeaa33e8dbf912de737288e912b5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37a5d0a3281942e39259eb418401620bad3aa06985fcd0c6b415120fceaff5c4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3440eb90f990d808892432135ec1e1c65e0230e388afb04a5c6be4d0301163c4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e10db254b04a6d385ade9ed80ce6cbe04403d01cde5e6919ee845bf333516a1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2aabd8bc963ccb50f290fa5cb6ff1bc6c07030c4a0c9daa205cfe83074a57f39`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68734d5d5c95ecfeff0b7f92293197cddc5db5d7e4a7cb8b717b9b10cfef991a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fd072fb4579e9e8385ef86f1dd82f452377057dd161844c5823d8b0b709b9c1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9ecd2d3ea60f2f5ab56b76aba0cd7ab5844ab904baa09353a5c9b8d9c18c34d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34f3757750329b3e2a4ea83ce42c0c2c011eb84aa463e8da8e0f277e3f4713a2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f83ce26e54903dd7a961299a003ebf7c18b1159e67e4412cdff3b78036e26d2a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e1d55a929de8324cba2a6de304298842666b4f7d08b74ae170f91010b8a1f57`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54451560e30dce9c62e1812677731acfcbdbd061b953dd944b73e882e50ab33d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb546e2db0245c221cd51de52bf18afaea9878a3e95c3b5acc16f6a3330dae26`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a63c4510e94812f4ba6f74ed1c4393c3b32c5036a40a5edc51ff95442454c168`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db00967f6ca4d1e23ee1589515c528745b324a0736665e3297aa1689ca038eac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eafd939cb5dcd412bc1286f473382a69702ebc2d190473d3ab66461cf34de9d9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `033974ae9f7724822cddd55cb113bd874951e8e1ac87743225595bff4209ff72`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ad43000e294185a344f14e983261c05790f4cff50af1a9326c2bbfcee84ea91`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `940846b648d4370d9f078b086935c13bd41f8c9014af861bf17ecfd89f9e78a5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed02a413c1cd94fdd6f3ee8649c323e1a0751622f0f7669f417464925ef626c8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42abdec1054f17a55585c60601b6974bde04fa887911bc84b4e1311496443d6e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bf09232a64c26208a2efdbac543142dbf443a70de389eccdeaeb65c3a64af57`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eed971f1ef5c2934d11e3dc9c8e15a0d10fd094df25f74135c36960aa8bba7c5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfecce7d8ef928fc37a3355c30847dcaa7ac448e7ab16d02f3fdd51ecc38ca63`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf4bf6f66ced479e93dcff005dcbd469747128d31697f079564dff2df44b889b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18bca562c4ee0bf194439d952c1147e536ed1fd4705d60038960b874f73753af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76267130755666000edac0bbcd37d6ddcc001477765ab08ba2b3013520e27b13`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `deeedb01be116101bf5e6a5a88f0ebb196e393c5dab544a693991674565ad092`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99ee37b1ef81c2410fc32d2ed0514ae0b0b9d8105002c94ec1ccef21245b240f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43e3b600174e514d300c065b742cda38c43723e94996169132570a7d06ff0d01`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `640e9ac4aa157cdad945ae7678c9ee624eac6df87b0717789165d41d0b4d52bc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88a69af37d007b8a83f9dcb38b330a00b87159238761cc657e7f525f6ba79f42`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7d7886559721e359340db09e60f9605a23a78114b169ff17e1c1d5144bcbe82`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea147e805f32bd0f31dcae7b09c68e1db6fc8159d07cb703ec41c8e616a5eacd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `978f698fa32357868bd8b0ae17663bd93d68e79eec7a7896c6cba1a10d61b6f2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27e73737aed858dd94d9af21bb151dc3b9a3a063c835e4a5739f31bffa595c93`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `134de9f036b704e2dcf5620fe14cc817bb47eaa6726c7a01d9995cb75fc1275f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9afe3bfbc9704fa8bcdec40e5fb435ba729dd3989cb2f623f3e79395d228dc4e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45e6069b0c13c5b8d50729d7b18638fca404bb690f016a53d33fe6e176c2ef79`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18c22ea31ad62a287c6f386a5b6e5a0d68fb246eb6ee37c5bfe0f8f1bf07c789`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffebe23dea66ddb0d746d6f526e9e9fe715ec2a020775317464e98ebf77d36e8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0e6c88aba1917af24b8cb0b14e4a44c4cf2bd37a54a4ad949ab50945c44d975`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ff09453a6ba5f5046dcf4454c3c6e06b07cea10404afcf39559864453ee2fe2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcbd74a82f1661798f8f0e5ba1fb6f53a733de4b10940ca37636247fa3903eca`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `618a7bb4453f4434c7741cd372958ddaf95ced2f140f7687d5999dca0535dde8`.

Go returns the built-in length of the visible slice. The Lean theorem proves that taking a valid subslice gives the difference between its upper and lower bounds. Its list view represents both nil and nonnil empty slices as empty and abstracts capacity and backing storage. The Go fixture exercises actual two-index subslices and compares with arithmetic on the supplied bounds. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L122-L125) · [Lean model](../../../lean/GoLean/Sort/IntSliceLen.lean) · [Differential comparison](../../../difftest/sort/intslicelen/check.go)

Go 1.27.0 and Lean agreed on seven boundary cases and 60,000 samples on darwin/arm64, with 20,000 samples each from seeds 17, 2718 and 65537. Go passed six independent review fixtures. Returning capacity instead of length failed three fixtures, including a nonnil zero-length view into a larger slice. [Reviewer control](controls/IntSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/IntSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 7 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IntSliceLen.lean) · [Comparison](../../../difftest/sort/intslicelen/check.go) · [Control](../../../coverage/packages/sort/controls/IntSlice/main.go)

Previous evidence SHA-256 `d2e63786a7c3d09cf3c820624c31a7444adf682003455a5b6ab2757f5d499200`.

Previous evidence digest `c4ec0de9209cb6b12991d3f101ee16acdc8b1d86daae1c91977e39bbecc21da2`.
