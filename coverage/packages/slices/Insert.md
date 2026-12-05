# Independent review of `slices.Insert`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Insert.lean) · [Comparison](../../../difftest/slices/insert/check.go)

Evidence SHA-256: `e1de9e6d7a8dd07540e15de20c616522d2dba5eeaed2a4b051bd781949c33569`

## Independent review, 2026-11-28

The pinned implementation checks the index before the empty case, then selects allocation, disjoint copying or the overlap-specific rotation. The control rejects shifting first, always allocating, and bypassing bounds when inserting nothing. Fourteen boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `eec95a97ea36c470c6058ff297e2cbe01dfc712dad20e05080ca1929f82c62a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db528a70437f7055c26858989a431b75d325b04d4ecbf74f1fee5f5fff314d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9038c02a7c2f1d2f80cc98077cf5e2d0887046e1de8a4ecaca6d5739b9bd2ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f41a97bc471910a4520e95d36e897c692a8be3fc5700c7074dab240511026950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9abdb56c1819f3696aeb6705abce2910f447064a8081321fe0cfc0522a159a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab36950a6d002f51e31eeb0790e691732f46382f642524e165569bb77e63539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d909fe78d60c62527703d429576640cf883235331625dece7426e2cc458f9a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc166f1edc073993e47cd863bc8fdc5a9a4c3a0c685bfbef9ab67f53af16828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a850dc639ae311ce301c16cadd2ccae9835c7b2e7ff454c4070730d8aa35140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c864f1499071682b854237ee27d159e43d746d8330ef68bab8cc60fe0c300e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd8a37256881c292f2283faf1d52192e3738acaf2d11042d38be80dff03bf3a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c76acc9f5ddd686592609c0f3d2632cab143937909aa02ea448dff63cd368a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8bd6a924d2708966967b330e5400b804eb4c7ac576c68ca8f1afa42d691ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af2bc251bea1a544be65e3d88612f24c5f6c7877dca3d80bf6122bb93e9157e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc58914ba8d733a02bf8a5fc95001491d6b538e78723ceb276882f6edca02bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ffb6300eb2bfb40d8add9ce6c2920ef56638cada498f19edb110f477b7ff2fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3152a0bb610f733dc43f905bbf3bec64673004f57b6c5facdc891d815a28e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f176af7c5e9201989f3e376d31640e2f9afbc0922476a64cba5da714dabf2e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d57d4af7bf264779cc09675fef820f24dc7f9c7967e8244b75647547ae820e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3796b76d55baf44edecb6f24077037721c74b24cd02e5ba1fd51269b89ee10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d007ba07d49e4b47378e5bceb32399f1fbb2ac0ffe38304acf8f04506fa6cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b74654d412d0f5db55b49529dbbefe427562789300e80d4ba97660de3d4317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdd20009864613759520967d634db63810e2e6707853c345720c2d6ec2db17f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `724d2f0cf8357a92d5bdb6e5394485f76c49cd720fe31ae23fda7eb8f6b753b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabb1ecd01f14db04e9a5477765059aa6da158bf9d3437d03d2c139177a8143d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4490ccaa28d6f6a6a7dcf546e804a19e2b0f1f21780d05afe1399dc56ee6aba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b3656a0ea4cc9161dd89906793d39849b9185024269946fb9490cac3a75447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4437906205764aac4805a7931b279c3ca1f56763785bc461505e013dc2ba551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc94cbcec910340bf70a5483f36134cf4c309f647879d4b352359a7f2068cdb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd105c1dcc86e41ec196ac031fb0761453759fba0699a8ae4556ac2b0234262c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c10e09d8d584f4e4e1e58dea1ef1236150150af9d65ae4468ace77a275c722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1bdb2ba38c0d82c635edd9f39c264356b5b2e8038a64db93583fe583f50998b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc13c69bd6bc87ab15c9c0c0440f9ad04fc8e5ba65f3722a86990e40993aee44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1214edf669ea2ba05d5cd397f0835c0a1ccd94d6fe90430bd7bb8fda9f3592fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `060ce5808fb92863f15f6ba5762f561022e03b6156ecc7dc0e360c0e55df063c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1fe87337ff296c0478b4f299acd566ad1fdfb0511265fd346bef3204747172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42f02853f57606dd78143c492e0f2c70f5eb37fde61610bfb8b1cb9a48ce42b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae206e60d49ed75f963804f6737141fe0957b03c977beba97e71f35290db2d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de08f7f5d46dcab55893f750d057975baebab87fa232acf47d9723629dce3964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08bdc7406caf21fa732dbe2c1e66e787fd537d0c530584b179d0d37c045d5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96492b77dac7892fddbb57ee2143674a0d38147e9936c194eed4c9d52eb11b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9424c5bc38c714aabe94027982872fba038973f9d58330666098a6c73d0a72a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789b7b47916e029740e5a2aee75cfc46ad278ed0f4943bba93bc512a71d8fff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb1cbd9023e4d9798da7342a21a5f44919f3f9c8f1f47d28b6b98b5541b75eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692b6c7327ae58598bfdb34bfce78bacaeea78bacd045b7c19caf81ecffa8c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217692e3bfef435febbe98a115418a08a6aa0a19d353d15a70aad40b31b7ed9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f355369f4f6b149113fd36aada47bf1b3a9f987b0c896a590638204c75a0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d342bc7c6c17ed52f4e6609fdc312f495b8f15f1da0e13a194aef8405b7ef0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a985a0df4403969acffbc8343c6abecea4c93d2726a83d44b5fc34cb5d8d5671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accfc561582e6b01c06840d865bbdac09bf7e01d1a8ebf1674117dc1822e2bf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e647ee42720bee6867492c18f9fa90205b2b5974caa4d5bebb146546778f2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7759f6102a32b50e702e22edea955f2eb7459338c8a5a29af896552e399ca54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d72257aa0631737f30f97e880eff1251977d850753c3805bbe0d7e57f3ba3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721b8d5f3feab55754b4e86c67a203c124277a2e28e33dc1a8ff5462c71c4d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b3c2f1c9db54d847c7ef43fc2b12e25d7977fac61dcbd4450b2217f0f5d087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a561a8a2041134c9f2de3d6ffe85b00fb957bcb2430a53f07a24bc847db149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e5dc4ee3abcffcb3686d6f44a4dbe85e5439c8cc825a257c161571d4eeb9865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c9297ead60af1044373dc821828703d2abbce677c8cc522b9d52beb929213a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2791f28757e73651ca551382018a6f8dc933ce55ff9ce542809ee04da393a96c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4abbb999cd74ab80d35fd6fb40caecab413684e61af1a1c9f0de040caec5c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef291f206f90cf66f3287c5ce906a91f9ac4a47271ea47ca674df82c13f11c3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d3dcc2e30b6bf7c34a87ae28f00d5ae95bc1766d91f4c63e37fd3ab7f0f4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1365e77f904e2ae38733850733b8ee5fbb5401b624f84419754558ad5bc1e473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b8bfb3fd1fcf0dc848d043893e8b017887e2788f080b311293b5b308d4457a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d71f44cf1c1f44b4aeec7b003e44f6bccd5029835917fdc50b37cdb1f249a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba8ec3227651c71a4c9a05851f4073d2a1d82dfbb457c290f0cf2ab11791a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d2c188c47db5b8e50eb0d98a9b0235dc835a119621de40acced23004fb39969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ab0fc18929826dcaaf6f7e6babeee37f2a71303130cc03d642a8a4000fad0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc44f6001adfcd388bd490b2a601957a6176271730a281edb6588505b1c35b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1bedbdefdfedcb8437723c3b45347258ea7a1d0e731af2bda0a0fd88a9fcd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a46a73b4f8d799341844a8ee7053b32404dcb2c1268aac8239aeda62ab00de06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae91067d121e6ffb65fa90ef4a6fbca80fd8a8481228fb7b0a8c1f753fe90e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5c6a235c8ff15feb02e61095a42c25d33504fce66b87921718316fac0f99ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db720eb5b53fd6e1d305bbdb322ef9d1713538ac2c992518c4f3820378df23b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be52ccfbb9ad60bb5f638b0ca26bee917c14207f05b0a78c1be9ac799b4d133f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04dbb8556d0ce6939f1e27c1ad908680de1ab30b9b0179c0772ada23f574f0be`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `222ce8778490387caa78aa8b9ba831b54524f2f9758fa22bd87135df5f73183d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0602cf3f713619eb477086338cc819e7278547749f1030268e613aac9c3a1f97`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40eeaa827eba58f536eb59bcd22f10a87d9497e7806ab0e6d5be16464a41e36e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03fb233f76439d0fc59b5f0b4e819c8eb75146a98d2e3a056a8ee831007ff1ef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42ed3ffdc54b08c406974ea564880209befe554e66889265da32d4f5b6e05223`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f86b6980c3c24a9bd4444e83b1b0f21d0ff2f3b368bf28572db46dab9ad85c4f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28322bd084a358eba1bb3825d64268ef5859d3f94839a67325eb22a0ef7a8e44`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `977521aaebb5002ca88f5c47564e5ba226e08ef729363fb670d3f98dd3fc01f3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c766cd1a5fd144cee6c71fb50e08ba2d0bbf9f12f41d2bb7bcf8a3b02eb60ca4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ee7d7571759a44d7351ec05049b051cd5251cdf73a7a03e0f9d93a0eb4aa7d2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d58a8902b8f80eaf02170f57ff3692546d296956732c54049ebb2f22ccf0948f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f21c8078ae5ca413e004b17db5c38c6d3e3acf5cd65c1cac82df76c368cf4bae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c6571429314cd599178ce121b06b1bc0bf40d82fbc123abfd47a8efb464033e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `741bf323d03e8e6d6c19e26ba8111d437e7925eed586729f3bedd1b0b6571459`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1c3fb81e2357c03076052cf5adfef5f8baba9b749ea062e94e33bf3cb8b0b71`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `712cdc4537894c7b8ed419e59264ec59dfa810a02619890cbfb51a66e0cf319b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1709e6609ea75be3b5bbe9f86f6cb1cde432c71325a85ca87fd8f3534915682c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18f76fcd64acc0ec54f2b1db9b2ddd2d09fd2f956693369a1ed96c65f7b9a73e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9eee34e6135300cadd409113f9b643cbb213b3970fd953d759e6062aeebd51bb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9b11a0c89146f7e190f834d3e18d9227b253ec083cd4e42178faa751c35fa6c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35d34f6a48ac8c4d6676ef178a45513f6f6f11fdf3517258e579062ae9b7b3ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08401568ef7a2aed67179e18114e0a636e90a144b6bcf70d6fc0239cb0446300`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7aba03039aca778fd74cfaa9ba4fe7f35fd56131ebf818b2ef89aa61eb9983d6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1602460f1ef71378cba53c017b80b5891101c1ef9b9d96d84e23f4b9b6acf8b1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d29ca320f07fcf1fbd5b1eba5c4adc184437cea279f4062bb981095db4308995`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b922233d70177206410ffebb33034b512f20505eefd970de962466d9d5ba56fe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `348fb53c6b5fbeab381b74d8d8f7c11732a03afbb200d4e40af3e4b978715a5b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52a7bbc5731ac5ca9ffa7f97938b7d78341e275d58935c03f83c78994a90eeae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4016cc37e5cfcdcedb632e328657b3216913441a8f22e4a319a1d50679a6fe48`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cba8006d26c898cd2e70c91b7e9110dd551f5634fbfb8b1ec30fe4f61c06856d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46e5e6fc92c951ff40d29bd430f0fc744618c7681b64afe3e79e6cc8031a15a6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74fd919197c7f5f73ed2e95eee92b116a1ef0192d77b9df429e83d27a33d6307`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8035515d7a7723cacf97d3f5a42d0118fb4675e5eac8bb55281b912922901815`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2ad84ffc914138b12a4fd882e5f181f7b4e9d61130fa34ddda94e761305da16`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5f8500d2aff539f85f69a65e60dfb44560e10c9c030228a1205f7452dd3d8f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c9390ccf9a4ff28241c9805438e10fe61eeece598835606fb8a26bed50e9e71`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5061f5d40908834b1d03fcad2cab681073f9cb88015dbe2b7440e462a3d23a73`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b8e4b4eb3fdcc8e562c74f07bb2ccabaa680f4a2cd8179c0c0e87afe2976699`. The definitions of the value reader and backing-cell writer lost their private visibility for reuse by Replace. Their bodies, the Insert model, and the theorem statements are unchanged.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f6e57c433c6b8a69f79e575fe26d1d2359268cb3103621a01cd0424bc1259b0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6c13369e2da087fff9e310852e5fec53791428bcaccadf4fc9001a95f46cf46`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a395af02a1bf9ae6784d628dd285ed2d1212e1159116fe8a694677f98f702c35`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23722e96c6674194ec4c09b0dd10c0a5342bb5628f6d96507cf78223db70c916`.

Go validates the index first and returns the original slice if the variadic input is empty. It has an append path at the end, an allocating path for insufficient capacity, and two in-place copy orders. The Lean model summarizes allocation by the final sequence. Its nonoverlapping path models shifting the suffix then reading the source. Its overlapping path copies the source into spare cells before rotating by three reversals. The kernel checks the bounds, empty, allocation and overlapping rotation claims. The Go comparison also exercises end appends and nonoverlapping in-place inserts. Exact allocator rounding and aliases starting outside the old capacity are outside the scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L128-L215) · [Pinned rotation and overlap](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L445-L467) · [Lean model](../../../lean/GoLean/Slices/Insert.lean)

Go 1.27.0 and Lean agreed on 14 boundaries and 60,000 sampled named integer slice cases on darwin/arm64. Seeds 17, 2718 and 65537 each supplied 20,000 cases. The oracle uses the pre-write contents, then checks the returned sequence, observable nilness and backing identity, original capacity cells, and guards outside the view. The bounds case checks the runtime panic class and storage preservation. [Differential comparison](../../../difftest/slices/insert/check.go)

Go passed six independent fixtures. Shifting the suffix before copying the overlapping variadic source failed the fixture whose source aliases hidden capacity cells. Allocating on every nonempty insert failed three in-place fixtures. Checking for an empty source before the bounds check failed two invalid-index fixtures. [Reviewer control](controls/Insert/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Insert/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
