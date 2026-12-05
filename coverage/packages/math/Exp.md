# Independent review of `math.Exp`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Exp.lean) · [Comparison](../../../difftest/math/exp/check.go)

Evidence SHA-256: `1103b7c1c8ef1de79f78c990c69d7e3139aebe1128e28eafbb38d5cfa71815a8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b43c7af224127b66c97741ce0646097b14ceac905afac41fe59940ab275ef52e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a4725f0abf00867ae6030821bd43cf61b98ca8a33e82f6271ec9d228041f7572`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c9b69fcbed3a4d87283571344e374ad342668760aebdd7004b9fb8bb2286a13e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5b8ffb3b0c9bde29d007ae8cab168862672d8ab478d7c4b9866c393b638a7c65`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `14b2ddd2157951b2693e9137fb61539334d8d108171f6ebce66039aab2cd6584`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b4881e96758d5dc8da1480c973915ce2574debfd1187c2574137eb2f6dabc7a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `18abc8c479f2923fd5625c56944074c4a09a0c5e74963115f72b4c476854b91d`.

I independently replayed 69 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped source and model match the integrated files, and the profile limits recorded below still apply. Previous digest `bae87ed733be95f688f974ed665c7e18fd4cba15e317e1fe9ffebb111fc29767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7feb86fbce5782f8c38cb4d1fadd1c48c67a44bb233d815814a931358a323c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3bf286243f900e2b139ae76ddfb83addde6eb2b7f0e4765296cd6f84ff1e055`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416c5ea18c547c7669d94d474ac5753ca681c29fc7dd9602775407efb68584fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f2c4ad0e6161a08820beab36da2e5915bd7c27577393c09037fe3fb18901c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9cfbfc43cb674b27e8ae5cd834069b54bdcef7e84a0c110e719c4acd701208e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90fd15824ea64fa2b81a21175961657524e015f85614a303d6ca3b39cb8a0d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f9b5073320a8970585444d269c2c6e2f2349d7d90c5852187c46cb97a0c7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3c7fca3e99eb67dbfb260c4568d68b80ed6a354696f8932b53e81a2ba19fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aace31fd06fa53b1ecdc0f6a106b1398a1f498238dea0aadc505a743f52f826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f5c51627965938c6d21cab8a77071568385e17f021ab7822d34549afd835cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54597139c8664157789145501590ce7efbb590df1a5f4beaeeb642876e25d88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3258090fcd9e93059781291f3bd2343bbf185259de7fac49e0f202da4735023f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f77811a50bbd244f35fe5ca96fe8001aadf828c82510a316c518ff9bf7ebf3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fac3326dde11f3b4e592f86abef7a37e59a5f01d9ccee8d85d84e369046b390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c7970c71112555230d57152e554677dadc5c386f0ac139171b374455ef01b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433f6a5091294677150edd9be80d61bda346606e10754db8884823fd80bfebee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c584418f6d78e9839bf97fadea1d428181539aee38a8540695e8f45840abb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d556ad66a8c61c9e196765908b7402382df424d4a3dd8c79eec13560681ca214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b9383b1913a3dab3da78cb4f094f8b0606fb88a67c2a23389122b12b9fd021e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `611fc2aeafcfc945cf01f6dfeca8d2d61cd22952fe7335aa9b0ebf9b8692a19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b61b59736b7526b672250db25b88a8b5980252811a2f0b5164c5ffa6b8e7d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `066873faddf654aa22dfdc6101f8f46cf8d57bf51567c1efc514beb1bc2fc4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9e701a3fdcdd636abb347d7bd6f9903ca78ae6d3f1b0513f494ddf6d114bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d44ac8588c4f265eb3b5fe96363f2d47b0d3a27af77cd64074537682c848d2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3dd0dbaa9ceb8a1d5ca47145e4c41756f93854fa297a341763278aa8a7cc6f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01787b2d9f98490d5b1380e763cf7257baf9ec6c9bfa19e2c7fe499d5301a90c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722043c2eb21c9abc565942274dd20159a6e866d1a13b6d24a6ce0ca680f5ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8922aab7a0f8c31c5d535728d1e4023a5da0d4975859c4761a4513811032a84d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d47dd7ea878de1ca5e305de1507bce39db8f1e51e2cd1ecff607e81e9a25399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba5d96958c821df1d7e5813f6813779d23509efee467e114be9fa547916f7f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84542c0c84f45c8308b79746c9275eb922b5cd9fb4fd0a6466d083a4b7188eaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e61822e7e37336bc04b228a110eb3c8a183c91402a40130428dd4c56693feae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f480a1abc91278555249566ab9e00dc749e6aaf1dbd228b6dc86942e32a26c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10fc76b4f9be08a13a8daf04f54bfb32e3eafdb381c5ab8fa792208504c7aa2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `807832537815ec763170478486984d86c3bb9717ea33431d4dcd9131a79a5113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261d8cc6e396a69a3ce1e9f91e805805cf63bd25c734d29504463b18744633dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918e1a504841cf831946a64c01c13f810376c87f08748c0af2df71c058c09afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de9382238cacd43ae647a94cf457164b366f5b3a024b4b97d9d39343da73e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7fdac1001a41c2794426868ed30a5331ad8a8005f69af8638b61246f4cd2c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b3c6dd0932ff7b33471d8ab0994617b19d9d01697a1b6b7649b34e816bbc84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33bb75b6c1c0ac7cfe74a106007357f3a204baa7bb219b5396a14c0d8d627595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d504d64cb87013b60e12297c898b995c49433aaee667078317b50edf79a06d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4affe1323742b94c4704d4e8b5d3fc31959e82005666c3cf739ec492e1cb4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b961064e3011fd9c2befa5487d1ae93d6b03154bd189dd3b8b794855715f4b89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2468ba4f093767733d86b4851748f00ec02def4b3fa98dbbb755d685affa35b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96a0fa7f9aa7e536feff2da24cc331b2c9cbe3e075f10b25968e5240ebcb323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48d9ec2d1e681e47455ac3c014821ac09e0b06e1f0374e962b7d124a2189dc99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ba22934e87dbaf8b480799fd957bd67044a5b013304a9d19992aab39e096f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd6aeebd8887616e2c5f8956250e8f11d78481daba5141905c746636070783df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6ec0815fd6cfc9b97900400c20fa3ed72ede1c819057ee467a71f47f86b864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476c09e4fd164fdec42f33f522e1320ef4d5594225b6a990177b8a56d440e91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c672e90538b86697aecd8cecd3ba5bfbdb828f04d2b046120c59575d190d291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a976cd6ca4313ff69e58a919f1c4ae109f3d733046d265487d9d8231236a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bee447376cddb0237049e5112a19ccb8a20492bc1718887b77126117326f22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `534f75f59a3cb02d45ae23ebc4b73f6884c9bfb25bd42b42e5c8dc1bc0812456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8938dbdf19e66acfc8ba3f5ce04c19953572cb91fe8ccb646958f6e4ae087f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce08b12a7a0393cb0817edc460d4393c11f3c134adee7f21769e1161d7a9a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c9bccc9c2baaf61dd9599d939e6cd195a85329929e4e4d7ac5c71abc955d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9909666e662f873146619c924025981e1498f9385dc492af2b7c1f154953a052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48ea6cb8e9e529814c943a8ee046f1516bf715dc60c36ea86979063c0b4846bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `029bb76388334a44391aea6969a845509637091bd87b15b4607eb84f62f92515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374918b8373032a4bfd5d9e395d41563c157b8a1ced6d7b8b10eb8c1ea610d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd37745b6998183b4f6582f540080838a7a61817e0ed8d845ed1e0a3d6b2d6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bdfd03ac8f282eb2d39b8b2c277de4fdc7e2a0b5ff0b985705d99545991d185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90bf7d0ac5a4fc3e551d3fde663f64ebcec884704781597940192f6489111494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9388f8d23b19ac4f5e76b40b2e59a79906c907e8089b54562a820fcff3b1ecc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5057c3d05cf8aaa447748d355746d3c2458c5ea7d4143b6fa8e3bf61e9665328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7fd807c0f4018b9329e4ac2f489f9cf801e05ac98b1f56456ed4487997751ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb23ccd4a962bde17c8dc3e204799661b5065b5a629cbf1b6a5dca1710a17914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18dc1c5f4b8ee6c5b563c778589a71d74124e3548ac8cdd1ba0bb58f9ea6d4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6df24e1c0a5d3d81fb48f84f52561b9bc275ee2333f45fef290d5ce0dedd809c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6baa33b7f28ad01414296fd03f6bfdf2f2669764bd7216562b0036aa322e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4f74fc84b4f67bd56c96388fe47673e9539c8d4253b1f806db1c6bd9cf94f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb8e246d54b2e15ddadb65208d87b526e29f614cb85086637fef9011e21a558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f278730ec170ff65dcd125bf08a5bf2d80a7a8baf17bce800bcafe598a61bc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `949ccfc3ee4beda6df23f83e2518a598c4a47b931ba125743b6842f70d95a343`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fabd868ed4e1c6d7369715fa14c4acd25080799d19415dc9bd96a71bbc743e0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d0d7b0c8fc0967903eaeb214dc7594cafafd69b072ab1b149a1c771716150fb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3beab20c948f787558afc20ecac0220e2e0077b484dd69e9f109ec8ba4854416`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41886d2b818a10d1cab574c1c8b3688cce4dfa39357ab367261f0310e51105ef`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d946de28f759d5071a6a179835a253b942c49a0a65a5639ca699c0cd359f716`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19bb45fdae25d3cacbeb0b0867260ef5d82d37a38d5ec645f6aed0c9bf62baec`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1137c7c7fe1a7304df515591dd8b4fd3b90a76fa6b77f49cd57b5ab437eddc1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `773a5c6d59d97c70f9dc6c412ea163b41f1c26c43c4e84949cd84733817388c1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29c6ada9aa3a2a756f2135650be91ca208993c9a04d007a1082b49c2340e0d84`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3c5a196d5fff8038a91ed6fa194b9914df956511cb78ac24fd1d6f472acbf33`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad15a67296f80a320e644df49c9bab3c829ba4fab55d73f995f5e8ae2738758a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `213452406e55515c9ce1c46a25b80e95a7deb9b5d0f5b74d95bf5dbac1b13ef7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38687e0aed6211af0a5e05789de59487d9dd45bc7f62f7055a1964bcf3202e2a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24bfc2771b183a38a03ac493a03d30cc0c19beeaf046a64b74e98cbbfa17d49b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1ad6140291e4d452a7eb1e153ad2f82ce58b8e4fbaddd180c0f31d4da7c5cf9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f610d023dbadaf288dd28569c1040a59a4bc7f5f93597893e7f7e49d53dc708`.

I checked Go 1.27.0 src/math/exp_arm64.s and exp_amd64.s. Arm64 uses a near-zero addition, a fused split reduction, the rational correction, and exponent-word scaling with a subnormal stage. Amd64 rounds the reduction index to even, evaluates a Taylor polynomial, applies four doubling updates, and scales the result. Its runtime feature flag selects the AVX/FMA or separately rounded assembly path. The model retains the profile-specific operations and special-value branches. The Lean theorems cover exact NaN words, infinity branches, and the arm64 near-zero addition. Finite correspondence is differential.

I ran `go run difftest/math/exp/check.go` under Go 1.27.0 on darwin/arm64. Go and Lean agreed on 69 boundary inputs and 60,000 samples using seeds 17, 2718 and 65537. The 256-bit series oracle differed by at most one encoded word step. This native arm64 run cannot exercise the amd64 exponent-index guard. The amd64 assembly returns infinity when the rounded index reaches 1024, which the model and fixtures preserve. Native amd64 execution remains for CI.

I ran `go run difftest/math/exp/review/main.go`. Native arm64 Go and all three Lean profiles passed 12 fixtures. Flushing subnormal outputs changed one arm64 result, and exchanging the native and alternate architecture profiles changed three cases. The arm64 result at -745 was positive zero, one encoded step below the independently rounded smallest subnormal. The fixtures distinguish the amd64 FMA and separate paths by their expected words.
