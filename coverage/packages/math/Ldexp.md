# Independent review of `math.Ldexp`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Ldexp.lean) · [Comparison](../../../difftest/math/ldexp/check.go)

Evidence SHA-256: `48297b23de062e30028de0596eac7b75703c720504ced90b41bbe1f6ff8efb9d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7627dae027a3130c51cfac645366cd10d79a551491a52b8ac6618fc5ce54fdc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c2d8f64524f805b84785f68a744565243c393af923092d1c8984b7916c0228cb`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bfdcd4ea1e432fd1eaa129675f25de7339d04715cdde352561252058160f4eb2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `362737fe20ca5082751dfc9f1533e09ac4c3db79d9a11caa68370b0f07d52ce3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `507efb25a96b3ba6fde14577aa2e0d958b7c40b746b33b34c0e95276a39f234b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da614c5d344de22bb07d5857b2f785cf718bc22b5db1b31ba0829f77fa05e9d8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `24a4e5c01d4efce4292d87a9b3905d74c6791ebdbd30adc234c67cf56a8f3772`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `51bb69cbda27d7ec1714f86ba203dcb70c39da6f7aa1de4abefa3b8c610976c4`.

I independently replayed 608 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `f0e5414115d7554e2df83de1acdb0242bb492b89611b35763988245caaeb0322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a7ca4abbaa3b08bebaf8d0a0b80bfe87666ea926448de7f9ed0622e1a45134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a13e7cfc4d01e7144d2a299bfa6e76647b49543881bfbf4fb297931822d85b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a619c7270483793ee11e12853b2820dc6846f95c84fbb1f79d9f93e4fb85678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece43242bf0c944425e5848f78c0815ec0065a624a02e5f6230855b8a20fe79b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f53d7cbe6e5884a262042d8de6df86ad3f01349b12c7068f861b9f443381c446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9344a4139ad15ad9d09d62504a37a779ceff7dcafd7c377aad8040751d10b6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3eb896d6d120a5be7321dfb7e51dd6e8214bdd5511ef129bca7b20f2499a98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc7d94902cd2b085d915233477ecde989545563b2f19bc537c1bd87aa449ed61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66126fc84486c13eb717fa67ec0bb2302c75c6872934e422752e91f613a621b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ee3e8e53af3e31957a81351531d09b9a03a1d1b0da9edb8e179ef3582a5e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36255e4380a5dfd70a9c6764e335c09039f1ca482dcdb96e65402a69e6dc6f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947dbfe0042c64182c3fd5d2e7f2aa4d370ebaef4e79b28ccfca08d73e9d3dc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35215978bea9b0d10abd8c49a44b6d766c82580f4e3380ae1e0d2ecd19964aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdd3e895fdfcaf68a05ec207b2497722bfc23058dd71064287788e389d3aabd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cda794c9385d17c5f065ce0ccc721343f6338f5483537409af3db3bb65da904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7d0b9b807e3b3b2c27dec06a07f02cf3a6e490d4c12cb35dd54e88e9011eebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d42d87003ba910516936c1b2b53dbf3d190db471bb3bd61701ba21d23a85ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `991a7148ae1ebe87676a6c52e658a2d7144090d1f3b0b6de031d034ceb93b86e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7704ba455b2ffda58dd11ab48dc323badb18d2f42d44fadbb91a7680d115f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bf25b9c62d4cf01246b26a2c6ef173f38af7302ea5bea2e8babdf52e3054757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0e2be45f792a454f0815f4dd649b94e1066a499b52e0c85cf7ccfb713275f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8deb14f451e7d722c89479ae88bade8d7d29913e0e70ea5ca9461f1904e090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff3e129ada3dd6664e03cffa9bc955fbe445213c188e570b899f1a02d0a6884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248742253286a63815e2add1ddddc1e274ca231bbed3964a7649afa41e1dccd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7777495e3efb954c824212463ec2e38b80008bdec54cacdb0d9aa1c96d2960a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694c419a1f787c525073aa555666bfd12f7a63522714dee063badc55d0adfab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ae412f035eb23d0458bc357e580798fc58111c2abd065d753bae5b991a561d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7febf1c06dd6ef5ea6404c63fadc609ea7c6c53131079e15bea72a84288e34d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15fc5832efab9d89dcaf534a015f3d20459828b9d5e907de4585ecc22d66a23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f7ce5b3e9a9db083ebf3e3ed134acdf4170caadf48dbaa9b1a204e16fd4487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b860d2923243fc25d1f15b9b55d98b4ef96a284102220ab91a03de2aec3936f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df58d48dfee181d7fa11d99c87203723a5e6b087c89d60b4cde032fb8321ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dbd5dc4125a92e204718ff0e0e2aa3f6ed9f5be6f96e5797734995d76777f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ae8959de07480a341235803ceab0c8b32f8a88a8a4228191a77c3cac476309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f8d02287c666cb08dcda5800dbc5ace29770589b54e072513eb864697cfca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b89c127cb674c96b626d2ed547017779f978f1b94ca86a39ad8baeced300b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00dc1f5538b9a46d7a45093e7d9f6dea755f9211603c869419272a5eb9838e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00462d40fde01557c42425602b16c43e1b9b434b4f54b46087902562cc613b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `079cbfaa30a76288537ea4b5e5fa0ef8db82b28865fb49389b6f82f26301088a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c058105a25e2255e037fd2cb1eff53ee2e0a649ad99ece9a85c88e0a7794754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6daeddff35674b5b1761597c7789767ecc77a2a474b5b47e16b065904ac4ba38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136e2cf2dddc03e0458b64bd4b12e35b0278cb7f85d11f587557e745013b786c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2911f9e3fbea6476946a2307e9f61d959bbfdd5676f9d95c667f0a713444ac41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c7342051668d0b23a97849e6c42a97a5a5c804f1edbe3a3670512b77475aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288444afa968d3e48083811fb6cc47c1d156abcdef3963fcab59651a84e154bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde595fc7554312c9d66b6c673af6381bd5548e5fd484e2a78a0d039964147ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5efa383c59621630ce6b59d18f919be60fb46667f51c7fad9a847d5632de9a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `393f0627edd11c9c2b29e7919a6ae94b963705c3ce7bed0d7082d907a5ed76e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac6a53507a94994612adfd5a7344911367c38b5b8d3ed986fda497b4c98c05f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be53766719c7c194cc434b2a69a71f460320ab797ea09411516083b27529927e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d607b33f729198b8dadad0b9537e12adb6f235e8583e2a2e32718155c68553f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c127b0e99bfdd7fef549a56b758ca80a04af20f507d2c4fd9e8156a5ded8d0dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf3fb81cddf1cd17cf35de624d3a4313132c7b5f393be4d64fe147446140b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9152216cf8aa86251dc9419d00f34a772e62e484870f648851862b80d9129852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865806dcfb8ea4526d993a7ac36ed1b0ace98cfe9679ab2df2557ff220dd04f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32d97a1ee4e86ddda15eafc63f9053d49d7ecf2191237bc13e619cde9c400d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b986af8dd634320a48025dd4b2fbe4c1c251d846fe6a35343c045ba4e2b5d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f741a182d69abd9f3576f0a569cdf6df38528808cd446ae0f2dc8142507d98cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74e2abab2e94619a679fef9355737bd7cd32fafe0b22ff30ef16d3c0e978e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b9c7d36406f0be17360c3735084531503392433f3acacad0073c439c5a10b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184cf88c80a78e8b494b23110ff7765a2cd9de9f5d42c70941270e126572cdf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5704be6a227ded845ae60b376e8e087cf019ed70159a6a668afc9fbf39bfe35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29cccb54ada0ad0c54be53b114f5d56a026664170d1f69b60cb75f5f78aad750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5d176c66154ad5060278d46338c36288ec70ddf4efb825a3aa43a3fa873f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add14783d5c60c02745ab77a785946bdc552484c64ce897d8f9b4f93708b72e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edb86d386c8752390469cd5182a3dd1e1b8fe250193edcc8f1a2ce9ee4b7ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd4073461a471d9d212d13c0966fe869ae75dfa25d37e560684c81bbee5ae9fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1559133cc0cf600ab7507e00262646b697aca9ca2577448e443da44c912cc7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36400bfc321190cbf213126748215a25237fd2b0c64487a853c72081efc096b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997a5f9579448cbe75bac60322451fd7660cc3b19816f921ef523d30f65b1b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3e9074c74e961d06ac6b3e8887bfc0188a9ec7df3eaf1b140a2a0cbe496df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f895b4c853be36d3419243cee331bcdd37655378c736a989eea943ee5f326a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a8d022a14f11f03535e5de27db47c084c6f02ff0f617e19a316b2cdffcfbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ddda0ef624cd6ae3ec2393b556c3529e80a0aaf73305a6b1c052029aadcf3ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ef4311f2255d7f5375094140d7166decffe8c23133a823e7871a8ffb45d7c8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6fe3de05f53a4107668c806751090509a45ba5e4eb97d3870cb046c1242354a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c196f5d8908d4818f94eac2c28ca6e0d61fb10c6d8ade495d531a6f0949ab661`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a564cd29afed2f48970b9fcdcdeedeb57cc8c98694092408595014f1f9c96176`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80c6bb7c09c6b37a28b4048bf18b66c514a1d9206fe332b87f72a080b8db4028`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9e1c84fc473b1f47ef8ee96b5b25ec4654c1d010066e0c3d2ad5cefb0e876d4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6af8de46211e464ed0e989c5c7f66e34b5f0dd5053ddd6cd2b570a1b25c056e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe356f2ba434aafede7c94df03f7bb8a9c752ba3ca402ca6737346cff2f6c0f1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0834f823a41ecebce17877ea2fb3966c10bde16c27b179ca76b311be77443620`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c876491546f692ffff9d44f0048729599e4f70bee039c0e690f5b4e626ce0855`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3f8a29c67bbeaad9cb846a7f0e366dc4d9e5bc96c5f9571a458f5cb168b032c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfd7ecc89290b746739f38c4e5bdc4e0ff9cb0e45aeaed4bb53e8e39eca4d057`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bc57edafa44361ea3c5c53d15c1b9e274cd2265a965fcd58fe22df7fde257e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac57eff503490807d68846bbde0544c1b627618c3bc0609e9675b1e09d3ef63e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac7cf69390b491fc06c47e2679b1031411df55d6fb3f36c63526a346e6f5c1de`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f81a87c1b2147f9b83e592ce7700bb3795c0523a3333ee22adccc641ea48b8e4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `397301ad56ede37092d45ccdb264283e14d19ccbf8a1abe8830b46f0dc08633b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c220383e9b9558ba4946e02d262eda2068a838d5e49625d2ea6d4153fb83a5a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fd5d7ab8c868fe6a52cca204b2f86bdba6bad37a49b532858558442c0df1324`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36b564a31936af93ef8ede7c5977413ce0f1e2dcea50c4cd7db2c10d30439dcd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `389cc64e28ac39f1606135fbf6e6ea442a5469137f2b3cfe5b9e922d4169b771`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4932d0a2cb0d35300df1bf9af4e3b702f70d9c9b67c9a73799ade7f692fb8b5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acfe14b21b55a7a0d249c60996306bc03094edf1486f405c91650dc34df79b55`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f6104ea7567394d675c6af27432fd727f1f01724d5acd4ada61c45e2c65d6e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bb48a886949e28e14064d5d35d1c8a4a3c220eaac34bd3cd4474789d4096407`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2822b3580b11907d5d4cccf8747354c8adf57515497ed57e5f86da1cba3a6952`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf606bfe4d8ea7f679724eee3e5425ca0ab98d394d8809b1a4d10d6be6fb8006`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f68a1ffeb8edd069cb7db323f488c0e45494e932cb92d84fd138b90805ac7238`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dab06b36eb612ca46e11b904c010da609b91d86c704caddda3a5d0260821a169`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d53499ef59c050fa119e1db9a89985947ef082ae70282d7d1c2ef952b3cae9a4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a945d6076c1cb0532d79910e4f5aa9fce648b2e4a4483d1201f49f730300a043`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2154246cb5c4530da351778ab75a8276f643715c27a0e98e55156ffbcb64bfa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a3a30eaf2949441917b66b0be1ec4753ee7bcdf4a9812648fafe520fd5afec4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62b7af2ee9b6a22689ade0b8ef42a19e482b868a24d77d616637f91cd5371356`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `71edbf45f5479dd057d9b4eea4d39b7033cff10971959703073e18afae1b8f46`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8bb54496e6b4dc6582a57fff153352535d0bced0986369756685d8d06411e2ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `658956a35f1b604a296932d64ecc1d801cfa03c9d9d7a8843dda046df6550f19`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `84e5d81f32b8e6aedc2e800c4ad047aa3616712fa0151d200af7d115236aa1e8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ec9ca9452334961fdfb98abbf4bafa39e47955378adad236a7007b348bb5da5d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `168035a9d9bfda2f6968989e84cbd067398fd3a5c4e07b8be31073d714f6fe08`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2ed3c4fad4b7a2cb332007abbd14ceda35edd1527809d727e47ae3a94726e90`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b53c5fea5b507d830b71f49314507da75171edda6decda9da3650c84315bc23c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2aa564362c73968f7d3ea056541e464149e18b8e2eb74ae13a6cacd0d7b69e55`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e1b3435a7b90186cd1aba3e601bb9dddf1f6371231f7fc66e7abe0c7d58d88fe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4193d8573df4f358babc0eefd8653231de9ccf750f90021a46b6cf1304159b98`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6473f2053c7875ae43affd2363e126a9b6f1dd6f81b243c6dfa1fe0d62d5ec0d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `51ae1ce5cf8b59d979e1f2473a8ed15e55b59772c7281d80634f13df1855c5da`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2ff618ef7952733d1bd3704c1d9fbe3efb4cd3c39c8e29fa28f1cb1ff676e95c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ebdbfd5256ee477f69ce12cb0801e8cffb2b95387a80d03714331adeab5ec48a`.

The pinned implementation normalizes finite nonzero inputs and computes the native signed exponent with wrapping additions before applying the overflow and underflow checks. The Go denormal branch stages the exponent by 53 and multiplies by 2^-53. The Lean theorem combines the wrapped additions, reconstructs the coefficient from the original fields, and gives the exact rounding of the denormal coefficient with ties to even. Signed zeros, infinities and NaN words pass through. This review covers the wrapped implementation result. The counterexamples to unrestricted mathematical scaling remain recorded in FINDINGS.md. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/ldexp.go#L15-L51) · [Lean model](../../../lean/GoLean/Math/Ldexp.lean) · [Counterexamples](../../../FINDINGS.md)

The driver uses the native `int` width and an independent `math/big.Float` conversion with the computed effective exponent. Go and Lean agreed on 608 boundary pairs and 60,000 samples under each profile using Go 1.27.0 on darwin/arm64. The samples use seeds 17, 2718 and 65537. The second profile disables compiler intrinsics in the driver and math package. Both profiles exercised the exact encoded words, including specials. The original mathematical-claim reproducer continues to fail at both native integer extrema as recorded. [Differential comparison](../../../difftest/math/ldexp/check.go)

Go passed all 12 independent fixtures in both profiles, including nearest-even rounding on a halfway value and signed zero underflow. Clamping the supplied exponent before wrapped addition failed three cases. Flushing nonzero subnormal results to zero failed four. [Reviewer control](controls/FrexpLdexp/main.go)

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/controls/FrexpLdexp/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off coverage/packages/math/controls/FrexpLdexp/main.go
```

## Go-only contract check

The retrospective probe checks 52 deterministic pairs of signed halves and twos with exponents around the binary64 rounding boundaries and native integer extrema. The oracle scales the exact dyadic with `math/big.Float` and rounds to binary64. On Go 1.27.0 darwin/arm64, signed halves at `MinInt` returned signed infinity instead of signed zero, and signed twos at `MaxInt` returned signed zero instead of signed infinity. The public contract at these extrema remains a potential finding. Lean proves the four observed words for both 32- and 64-bit model widths. Native 32-bit execution was outside this run. [Go probe](../../../difftest/math/contracts/check.go) · [Lean proofs](../../../lean/GoLean/Math/Ldexp.lean)
