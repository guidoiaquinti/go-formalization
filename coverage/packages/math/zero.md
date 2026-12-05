# Independent review of `math.zero`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FmaZero.lean) · [Comparison](../../../difftest/math/zero/check.go)

Evidence SHA-256: `3e75acf5a889f9e557c5cab738aed768db04e9091cf246d194af292cc0b13407`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ef37da36b80fdc2270339a03c6b63332b3af8499cc862b0fcb3294f2ddff90d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23e88bad95f1feac931a44123fa80b772bfd16dbad6355bf2ef512bb4b1497de`.

I independently replayed 258 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `9c5c0c8e99cb23851441b7dfa878ebdc595396e37562432232ac2b8e1222b65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2599316fd28d4b4ce199b22e7c9e4318f0a64e547c53b90dd65c9331d6f29ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20932633e26a53fcd7ae492d2f89abd0c5b90103ec1a5f696b16920c19818e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `645f3e38de3a04286bec1f126cea278efc0eee6bffc3b3ede5673878c3a352fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8905be31583af0da9c57af6b96883e90015c6a4706a92076d49f4d8c5baf8852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f5ebdf87adb41152d01fbb7c51ea9f9d0199f42ca6cf3dd48e9fbdcbe837ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb1db743f1b254132c0163090c224aa9cacda2feb3c0360d0ef564393d335fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `932035e17c3bbe4dcf15009489e0819b50f51e31833feea9771d2da234cfe12c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7fdd1395627fc9e7f7faaa8a6ab68fe7dd3d4c1eac1266ebfeb6b27bdad3a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1da45c5c99f3c9e87784fca54f2c2a5fd5b9f7c1f0d8d52f442ac3eee340bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da961409c6dc8e94d23c8811a28f648a12661bc4f89c7dfa1c9f61cdb21ca0a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99fe72c376d5ac4874760ba7d8404facb5142d10643959132378f92b016ee69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48e51299720ef2b22b77862d8ee723c722f26bbc0d38b399a746a1f83fac98a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40edc05e3c53dac51a89029e38ed6a9eed000b3a058c35b35da893e528381ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b8bccb6cb5d421b514c1d92531619d53ee4a3251da73f0b2732110cc89d5fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0814c6666c53df85253f1f3dcd97498e26bc314733f967d6799db529af3ecc5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac72d63a0a210ec72e7b39cb5ff9c1caecbc065a1cda6e29867c0233a88025d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33685f5ef956c86e94cb46dddfd3f526f8bfc7e899d4db5ed9c03176121bdb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae1b3d4216707ff424c9cbecec0f4a73bd1eb9225768cfecd8fabaae8c0e86f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201198bb3832607258ddc53b9e382034ab68d67e294668bcd11cc2c748d3d06f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5d4e39bb808dfeb75bba75604d071b92ed63e60047a463fc53654cf618e61cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25e1efa9f003adde474ad5adf5cd23bc1bdf5b5ba79d0021fc537933fa9ff08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d97ee9e06507b0aa84e11f3c9d00f1429b10afae65d667d205ebf4e4d8f325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77dd235030dd1f37022e6a17b8240c1f8b351108f65f2bae616b64c6ebc50e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2a98d4bbaa3008cee4d30679a74175aa11c333c138415738e80070721d9f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b8e17fc78cf84d4077de12cec579a500f1e5138edca3b3e4c9c16ca4846e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8de4d1ba6cbda12ebebcb4df2348790d41ad36ce6a5d043b593f75b724812e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9086eb5af789b629a57b2851b50e34bbc17a3355f355bf2a7d610c43781418a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e52d41c84d71a416c0679a9829662b4b9a976fb5012f26e2f88cf14af3c6d16c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d3d0281d07953a8aec033057cd4cb82e1830ee9480d3c909fb0c139e3467b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d353d15522567ca57232cec6fa5b6be1a52aaea5f9233e8e30721b836b6d657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571466fb0b874f55fb81ba31405078b893b9790688733f3cd115c5a96714da60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2cee783100e5491566612ff7658a34a6e86f09fe56363a9768e0e1bf9d66fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6b2da2be1a5a15f1424d4621cdd5743e0129146feaba74fc9bddb3c5f1ce5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56f44a66f252fd0bea2238354db2c14de9d74e77f9a1e18020fbf3f7904aa63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe86d601b4c6da989baf5593add4f2c1c4c2496c311bcafc0083f0142e7e014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba8462e07315d7da33d1f9091a8c7e52ebb48b6ea4b9ce6606b0c72ff8e066f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a8ecbab5215a19098d5c87b17c018b0da07b7b4c74dcfa58c9790404e40517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c16120246fc77f133b7f35bdfd5cb8a9df8e400c434520b776bb38c87e5901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4a5ed3128656c603a381000489a3e8778d49fd373f4d9565bb1139f967ac0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e98cce0d278cde8e1dbe0481947c44d57fabc6af4a9700a24420b08cf29546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `920fdd7635467697d4c7003262fabbb100dff829124ac5aaa21312e858b3dbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b6ed350e0f7c0a4f9d9e5aefcd639c07def3d0e6b104effc460763a7304cec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0ce6e9f4d429095111d676f230f4d1f704b26e6bfc5af9f8264ade715df4576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c943f1273e89b1c585ff836c15f60ee73c1726a5db6dba5ff35eec84f5545b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73cd304e2f46c34f4570b87bcad8f6238f78ebb4039b3301a3e5682f5b619b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23f062e547a03ce0c62fbfdde970ae1fbe543429cb83b31cff9c41666ae8e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f883132473b80246480ceb07f61d86e752054a465c8d70e03bd1cb7409d67c45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd41bfc5852d64154ca6df3d0526ac0c1d871e768286fd3b1057ee59bff4c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9af0783cc1d10025f6008bff4ab36ae55ea2ca0791838296599e90995331dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b68c19e32f822be3920ac17358b1342f02f5420e24f60dcc0d02831ce7e7448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b1a67102d9bda514458960e28a4579ad02f8bc8370365c1d6b37b9e398ae5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bad9c8dff7c32a1bc9d87738e61a189d328f4aba531bc4a5a434eb162146646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76eccfd50e869e97b26a8b0821acf40dd17f558ea91dcc45f6ebfc8457ce9cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd5f7b4e2c2230f3db39af4f709808f278eb415d99f63a06579c04f2a9bbbf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f86f74482e295b8e04bbd7206df135840510d944c4d6a7ee710961ed1d3359d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6a3cc18070f903876b4a6d4c4d854dad6f5824a33eee5efac8020a4f3321a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f89a42ceef274f391aa6ef309baaf4d52aedd5cebc9073c64306dcd96b2aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1718736875aa7635ea21b1f63a19f8dd57801e322b6e93f645f1c9b11745cc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07148e651a5ea4dd75a4e7d14451b0fb5763a8840a17d4562a46bdec32d8e6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe9c617ae03cd75268274ed57308d83de9636c7f2aa4fc22a002852804679bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cefb20f20b4852478ddae0ac12453aef8d63ce77844a52ddb245b48c3f1a84c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d724b6ad28dc557e5023e1fb9638a437a0b5aacf57209666bea908a434bc01bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c58e11e29523d4bb794b403f51ca872c5721653414339a07b9dc25f6d61a13c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8c77bca0e8ccf6e20fb1027b5cc3bf0f54e906d41951657b1fec0af6359d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7837875cacd95d91135118126a4c97def715479f34b2f7d2bba5e923e73f2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a300cfe76e36a9a9daa617f3293985a495d52025572b0e88e1c8e1596f961199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd8af1bc9d715588cea93c0e04727d424696535fc15cd587abf5db6d51e3b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6def692373b357ba71f7627a5c2fa3f1cdd468b407eef761b45028d1b3eed3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e758ee534f8fb3b5322ec9b5141c5f91487eec5927a6084036e1251b8f8828c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f647044ca23fadf35dcb3756c283cbb73082141d48f1e170542428d0698e3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdecaa7ab68a958cdf4844dc736f0fd26cb1365732ab2faa2096b11f3b78b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0e530dda498b3f983da34f2a0dc734f45ce04d2b579808e43b54e5846a4e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13224b7e327760788391d736100d010c456c64ba488074e471d032f24d16c4a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03cea369534246b1e994757678f14cbe8bb524ff2fb28b2f2b67dca05ab1fd2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `632fa3996c685f6636a81969d0406f9cb81f4c4c556c7a1431d5008a4f49e9a6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e2ddba3843decd109e00aeb35e9054b2b6765f4cff59161b73ad5476bce1684`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1062479df0f79cc3781f15e52c95fd37dbebdb09cfe9a4f9275b693e3dfb1c6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a38181f1342334ecb23ee91b629220f8acf33b2c80cfee5dd474bb7ba332d33`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `188875610a2dc407bc98c48b01c5e3b5a637399e2a5e396dcd6a2ca60cb3e832`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7822460a8a3768b934cef4f4d0dde87f7e2a01f4d3b8d3488b64e098e05a44d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bba7fd141742ef81b21390d38394b3f9d52dbaf80b07148dab41881d4455953`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `534b1580a72f90d46555fd925cd2a3bc177228267f97a7315d2a98062829ab76`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `739b20a5fa1478c7129654e4621bbaa62f8a0eb3b61901c3887e99c48f53b3c9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `205b64d490e11613e427a570c00ef6d749fd1bf0edef3f2985f83524ea03cf5f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2d3ccc76deacdcabdbb4c18d4eb95b4c389550ed97d60794e22eb3a3240fef3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25c16820ffec9955052f30dcc8519ecc6e66594d69a07880854ca0a50b6b0dc5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d978b6038b719499f3c841183cc8c0f84036e631b08b606d3c933f3f7b2b4bf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5bd714af79eddc83f7f75aef6499cf8ff0109060bb6def0d7cc7ebe763f6b8a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5db75e01220b94494790d6e2a414bffb3a893248a02cf743a68dae62a61800c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daad2355f86ec4521298aabb0681970c996de40d8b9be59d6f0aece99b1e510a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8770dabdb9159db47aec5064d0c6ce1174e3fd03b64d694aaae95513910d644b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c1be8bfb346fa7028920f5efd3871e10669b5d94670a35fcec80fc9893f9d25`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fd4922eb3c49a4413df05c40b45f34a1605c227057f3c11188baec71d521a2b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeb049a19f79217f3c7ca1be7974b7368949e2f955e26e75722b12a993e7f65b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0f056d842851b1bc55138378b83bf1e2a7079750dd8d587a4202e6fddcf60d4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbea039fc50fc032522288d3866903c4e1bf903a2c0f3c0585eeea65e432fe5a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea8c35960c4a8b41ade7a5ee903ffb3de73b006fdbbccc48b307beaa5aee6e10`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91f69ec019e188b5132b2be3a5fe929091b08e67ac34b8c79a0ab89f16f038be`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78e686619630f2cbd5fa815d06e22384adfd644eccd59021b81f64bec179ce7d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e00e38f186167a0f2a9efbd5e59c3c6b410a3b689b22ede6290c169d080f2190`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eac6e1883692c2fa4e66fe37f1186bcf37e7c07abf8ccc34aa6d8f1d42f7d874`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daadcf45530b60f5c63f7f8de5c4dfc813a373cebede97770357d58e681eb59b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d81d192f15dfc95ae0d6564bc8401e7f7e6b722837857ebbd89623897076ba7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d171459caddc8676b5f64b935a665ec85dc24eda75f5e1113f036669d9e303d8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `606d2d702bcd0f1b933cfc3e9ab72c20c52c83c2651c5c627a35c219ca6eb54d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8e025131fe9ca30eb8c376586f3eb0ddf6619a70b6eba7768ca334486081986`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79390743974268351354609f1d9535a88ce37f85942f7f724d174a28a2ae7d21`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `142ef0699314d2a8fede89070248f84ab9a8db32a2decdc5c4e15f69ca0d0555`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e43a4eba86ced66c47911ca2c2f9e16f42c37a7e9f9e7143e1568035cb2c3139`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5deec28ce2c90c188fb6476304e41be44aae0ce27ba509307ef74371eab610e7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cd0790e6569a194a8066d0be4885f2f1969115e87f639dc3b76aabeef8059a68`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `894e3b407f741923e4fdbf0c2aa53d836e16b3e3731b351dc528c10a491ef663`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4de134ba7b4d0e954f9775e983942b4854c322d3460a6949e9113ca77895ad94`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f6f26c408b9192f495a89a0119cae21551a8d24a886778b31d8e054a882b0a8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0248f3cbf37218113bfdfb05f2a0c5c94081274f79c785c6e8676d611db15c0b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa3b16f48499a762db837eeae695d5f623d4d9a8a04dadd4676cdb61236f8463`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `48b9c297e5fc58ad3adc0d083364e8f6a77cd6e3f35a0d01650a20ad2f175959`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `599047e4393e02c3372481f3f30f831961fa8b8597dee0ce429e09468e8dc813`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e4e78b9bfc322ccc62404631d07e30f3e2bd8923dc10d06871060a96e6b7f696`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `864d2d1681cd29002f70ea368b4f089fca439c51fc37b1fffc080144402dc1d1`.

I checked the live comparison and the documented branchless formula in Go 1.27.0's `src/math/fma.go`. The Lean model matches the live branch, and its theorem connects it to the branchless expression. Shifting right by one and ORing the original low bit produces a word below (2^{63}), which is zero exactly when all the input bits are zero. If the folded word is zero, subtracting one wraps and puts a one in bit 63. For every other folded word, subtraction leaves bit 63 clear. The final shift extracts that bit.

I ran `go run difftest/math/zero/check.go` on Go 1.27.0, darwin/arm64. The existing overlay calls the actual private helper. Go and Lean matched the branchless formula on 258 boundaries and 20,000 generated words per seed 17, 2718, and 65537. The domain includes zero, every isolated bit, nearby values, and arbitrary words.

I ran `go run difftest/math/zero/review/main.go`. The overlay control checks eight fixed native inputs against direct zero comparison. A mutant that omits the low-bit OR fails for input 1. A mutant that skips folding and subtracts directly fails twice, including on the largest uint64.
