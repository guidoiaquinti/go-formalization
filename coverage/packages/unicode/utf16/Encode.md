# Independent review of `unicode/utf16.Encode`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 344 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/Encode.lean) · [Comparison](../../../../difftest/unicode/utf16/encode/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `1ea51a9fb050597b3d709ef67a9b3b27047cfb25800b0193c2eaf5982325f954`

## Current revalidation

The proof specifies the concatenated words and counts every rune at or above U+10000 toward capacity, including positive out-of-range values. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 344 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `8bfbcb6551944353c7b859503f8b1724cb02ebe3ea90d2ad7dde7436aedd1deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1502f741a54c74ce423febef6c86d8f0364e48e947641699e88bda179474f00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9bdd4f5c507207858d0cf96331f09ae94a9a1153c5f6914a4247b9a7d333c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc8e93acdbec56542522a0b3f91a96623a0c4cd88e37065d4c7d1dc9ef571fac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6ddfea07c7d522e3909b5a3147a37c9e69a0306aa5f235f6ce31bfab6f4cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38ce1cb95eb81608fadba258f8baf601c24965110bc6f72c1f96305c6440f81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `802603c08db53700a9d196c63d999f8cbb70c3b76d60530889942582c269f6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfac1601fc923997e83024f454b41e1b5285bd8be2e801a9d03ce613e47eef44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12510435f1ad4061dbde20c84059ce6a7034db69b4f700973e537b4db108085e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5461d4d50840f16f1559ec9b9cf39d72f7e024e2ce01b2a06ad8ca6685dded7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89679b77415188989ebf9f3c8f4212620710301394614d705fe8d9dbbb087aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `678c2c6a0a6dfb7815a221aefe792fd6165108bfdf70bac029c132d88328fc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843bab766bb09be894ddf501796d5921c8578bc5a4f2c216943460b0a0dcf7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e8c6ed68309910596b63cd0b43a9b143b3559e20cfce5a149432edf4d5d6d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `983a199128a424ed873b88f6adc06e7f54e6b9689921eb5f40cd12138afb1b6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb588aed07e2ea4f2cea379bc5cc6c6f30e619c706f9542986dea7f47b55c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead2c51fbdf65dfe2804a8489460d0adae40bb5f49be0f9345f3944d6a1b0236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff9a2bd3aab6dcdc2611a77eefa27ec7f442786b93ffedc0284e6995c1efa1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452d5073b72a6f42185e8fc4093fae56b8650a16640e5c9527e288d9209ecff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa4180fed3bce36d8858789e1151f341ed8af711f106c5f90ee2b91ea9b1398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29dad074a4812b6879436d166e3d37bb70ecafc076ec356bf04f972593360b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adec9538e21e5124fad1c2c4801cac724fb5c16c217a4c07c103ea3bcabf09a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a47c73c1b2fc9ede7fcf132a33331c4842b952a31ebdc41b901fa4507329b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465f49519d892fbc2fbc9c8f36ae19d541a36a7a36973304938896ad7d4fa68a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada2047c9e0a084b341e264d4b84b4816df5345c383bda6fb98ea13c70754d8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d894cd6a6d7c753f53826f8e10db7f814b8a607fe249b8879decce24bbd6650c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b927a0cd912557f472f423f594749505fb2dd7ee6dae57d35b47748d5dd2bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b73db57653080921cba562212162b140cf027b71eb084b5ec53c2d7bc82cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba7f1d6c961b77db09755b0d39cec8ac2e100e56b41c3cf9497be064e692cd46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ac4b441b8e36298c342308aa732ad87b9a25c272587b5e5115f2c861094fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f30fa2f0355418401547dc665c9e81b21e54156ba3a6b54310807293fb59d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a57f3d33706b56b6549f9d75c05bcf0d7a0d1deb8f6b09d97275953f2517134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8178d314b4d7e82d71825f86b3115e475cd04a77bf2ec8a9f8468b9f4c22491e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f61b99f721dd0184d3d3b39088d38dde4711e5e4019a0e9c1436293cdab91aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb95d3c177d2b3a9a37ec1bd840bd159c7bf32922c244ea1a51d4c7adfe7797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d3b4111b0cd1657604471dbf86d12cd3c71affac659797a76300950a798e301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee70a631394832adb25fee7952b0d8cc19aecd57dd19fb956a66f56762f87e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4473e6e1bad30dbbd8ef069e43dcab912b10f67c41ad247e848ec434781ec920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459b8ef16aa64d713ea0c93ac84ecccd6bda15c838e4fdcf519b82070ba6ecb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46702dac74b1b2c81a7c84703b59fdce5a912166df440360c64a85a91a640348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bc03e5d846e6ae0a8b4507a9f9c80fa4a54ff21cd78bc3024dd250045093ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d231baf65ef4877081b2e91ea3876baab115df184c7de8a737d3a765743ff83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69b60367c28e2acd67bb61f86b9a26aced15fda8ee6e0a7f57be029a912d3379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98695fcc7c712e35b6ce4d65f5066cc8ab943ff2c7d240c8262bb15f0db2b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e278d958995708fd2604325be52a3d0720276c3a15778a982c3fa07f66a251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ffb3f6b4bb3017fd47a3f2fe62e2296e44b96103ac265066871efa778a9b01f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b76be2ea4e8b2873857654d079e85635b6ff5672fe3df3dbaf5153c81b6bf3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd9185f26fc2746f192a50a26e5c0eeec888eb881690872cd1206727a8db61f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946b6e719e6aeed929ec9e2e75b7330342ffa6979d0d24120b7fcd2ba74af725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eecae1022c181fb6476cff850bd0882c9591671848a1485f73b6d1b7dcbe4b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeece0ef514eaa7f4b195cc30f5c4b36fcaeab6e0ef4d5639176be600ee5db58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98905fa1bf218fa2c2fe3ba91046711b215e6ebdc4ead20a11bb85437af1b5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ce2f8989e14121c7625f9582f8a4d92bfc347c136006981317c4816dee0a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dccc9cb663c40289becd5c32206a6251567baec95d8e0f065982ef64b35f87de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6f4c64e83749ebdc2eef8ac4fbf62f9d52eb183cade71ab9a6211e8597254d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de677dcfa6820490101617b46d60fe4c95769310b1927a39dc1cf314828a4f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c42c1640fe9c3316c41ad9c52f9b3ec699cb7688ebb76c715aff49aea295b3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a53c4b13a9c493edf1ec32462ac072b1d6c12fa1b86be20f4b8fcdc473f9d0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `556f29a21f5b90dbb2da9adbf9cbf0d23f7e547684e5a37fe6d07a6ddb45db17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b817dac9793618c4475cf405fce24007086b27b793f10b23a51d3fb96aa7dff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5667873f9240362c760dae9c89a6c5b70dd739a383a4724d458be3931d8901a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c035b19000bd0fad3ebe14dc110f2f59390085ff17d903d5a0e13d3bf93c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a89365a5a25125ef550c1dc942d0c45b227556a5a5fadb14845781ade20ef91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512341e36f07a0a579367dbdbcfef83e9f48ba3c1fe64c005a28f733efa07c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24834ed2ae4aa7f48a0e4f3f8981ecdae01311933ed5a59eec9881c43c98d213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5135bde565c4d4ea9e1ca8714bbfb7bd80839de7c65da5b5e8da84a793d85721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2df537cf7f2bf235b20462cc26f81b947cef6b3b83832b76e2fb76816bd817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4cb667d06e917b39303fc41ad9f0eeac4fd0c5ab4e5273ac79b3b3114c470c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7850b67355676e05d992135abc8a32270bed5172575439134677d2003ce0098c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51d29c9203a147409d9eef87800f2ed5d360d86e944ddfcd3c88d7a9e04ce98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99bfbc0656ab02ab716d83f9f8aa2ee0e554d203629f6b09b61117f83ee8a042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8f2cf2bfb8eeaccc643f87327a315139c56a53e9513593b1e26cd63add01cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ea3fb99dbc355829ceec99e2cd27e04829d99d408119b634de3ba2a00bc0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d16a430cfce27f2ad9ab1b4a1f972de9570337282f375e1ee17efac10e3481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de13b999b6165ab995922927380ac7f2585b0f600ae4eaa946a063550691aa1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda76a2367aae109e65b4f160702e6a30a7a8549f313225fd564448f84b62b57`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `870a0e62d291d50a4b9c179cda0a6515b2ecd778309d21dea55dfc8b21931293`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `219ddab85966ff54ebeaba3c4217c4023e903fc749cb53549d8f7d35125fa322`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0835040dd32cd6bae35c12e878107e17c7f42351c6260d0d0ae2598ba797f5d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac8056253a64ba6d05528782c4cbe521ad470385f7b6cbebd00946b656cf6fe2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `215f91e4938b608e4b774f68112256b0be0e1a1cb4314b9bf2c83d75a6517012`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `395c1b12e69d63f50be91e3e2e230342cca72c49606d9115adc0abedc4ae6614`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef436744436af3519365e23e0653a0a89e8bcd20cdb1d22e411e10f7cc71ebfe`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ae6fba81a72866405aa0950ab3ceff0265bd4d35f33a2c69b67d5f74c618409`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9838294ae83e6f7854a036bf2c8605324cd69cdf6013d6be6d4f261d1cff74d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0e61e4edc56aa203b4a93d0425213e3252df7acb64f8b9bcd40d5389f66821c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2922c0670e3cd78cdff521866490c15c277030b002e2f38847ec5e70a3658d0e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc255465b68e6f4004c7d27845ad8a9c548c1b9abbd890d9a0521a16c3e92f7c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ee6279f6e63c9a336897c50a510aaf3edd9cf4039378fd6ccc5645427a92918`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddaad4cacd12697898da7b14502777de70885e6a5aab5937e790582379ad5187`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9847b37d8b660b1d4f25c5f3bfa7e489d3307686713e9b1a7e6a1b769baf1e02`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `536bae1f26912a67f006d28ea4f52ddca4dcb312aeb3d38f1504439d8ef87bda`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9fc7a3928d4a7cf29e1c2aee8048d9f4e707d68a46eb07ef0011f329bf63547`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49d348624e3370d8b51ccf185f7d46edbb7a08a07429e34ef4ef28789c3c1539`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbf34f9a6dbc4d0fe6ec39d723f4b511382414f47809842722b3855acda7b2a8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e08b05a37bff70bdce31cfd7eee727debd5dbe6bc3da27c72bdb273c56523cb3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8b1ee1d492d49c52b771360da25924bbc8f65171d9958abe59e7065863bbac7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7537a948757deeffb6a438c9cef4efb67d9b8fd13df273818d9cf27001a904d6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91f6e6387adb7c675e84cacf934871e30fbf63b7cfee218fa27324162ca7b312`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c252663bbf2d229601f22c75b0b30dbc6a9709e67b3d6f6980c833da327aed4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcab4671680a3239ae879dbd27355595da1cae930539a29696a6c0681ac90a81`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7210ae8ac81dd4ab2896607435b12987236d4720b173d452a11fa9bbb02e07e7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `561f555f5fef8ecafcdcc66a483e4bad14c660cfa177498bdc99b2b6f66b7ef6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff073c5bc0a6903070f5010485974d7fd4a1c39f660aa4c4140bd212b619e142`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0edc1cf97d4597437e0e00fbb83ed1fb69ba19677c522430f9885ebf0fecfec`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17498c854bfa45846e67eea8e3a268ddb6413a19202e6b951a44a38ba1ad8fe3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b45166466bbbface2b43e52b999ea8389bc0b6b6e52e703f1cec56a4a06464d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4e405420ad02b925e79454ea376640393cb9a3be9406bf8bf9352411e037902`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b582597d3f1c912bb9fe01c717d3b3027c0e78d06fd09b3986fca0988cbe1ee`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7606f02abf63b0f9f6ac7a3f8e8979cbb931c390a8cca58729507aa967a88d70`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8f9ed1b5506d417ab567db717bf3cb7173faeb4c0935fc74db58437583d74125`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `58da3337bdac5a33fce3d54461f19f15ef9c3b7b197a2c4774915b86ef1d7c2b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5c75554b19a75852ebe1666dfb2166ae31fddf0f5ee1d6a11e0de5e3b03dbf93`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `46abfbf2556d215c92c40ffb0d7addaa2a508ab6639fcb71a266172e90d2802a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bf38806e7e149ae31f6201b992661097e2eb20b5f040943d883d7971fc503e92`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d05bbc4a88f796dedf2173910ea1eda87cd978ebfdc3fd8948a5487590f9124e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f8ac41f2060ee47922e0fd6e89b57cf73ce329c1e2233621d86556731331e3b0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6fc891d9c98c3af3f8e77d83b0f262eb796182bcb6752a0a0a33f565c176947`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `94d5c177923ba552294dce55d23b671b352f662b4b3d3a6c6522c35099f15f9f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32963c1d692117a2715272f37551f1c6162d2d47b4c066cca4e38d178ab295ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c74b81450be6b8bb2e8d485d9a35729e4449e24edb3369e8ebdfe71606ce0d55`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `39f7376ddee1eb8f0b9dbbcd4b32694f645c925efcdfd59e3a774c64140067aa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2f08a4c8d5042b8d9ea6edd74cff4ea85478e6e9bf92a1b2ed52684c8c2775c1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c8fab26ccbcccf0831cc15877ecbeb6b8780f7dffe913f1a2eda34cc00165109`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `173a7cebb5d37874410818b1c3257a47a48f4becde94dcb482a333f3a771e936`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c29f398ba8c27c4e9b476b6a12b13327662314ba30ec85455759780befd99ccd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4a772e3eb514bd06097d95b28a9cd9ee0f5ca1087adebe883fef1f2963cc4acc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0e79c8de0a83be0869aa49651dab623596e22a639e8701d3e314ce3a1778f13a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a93be1d0baa4b63999b141abd0f3c71ea257b687c5296b9f634c52b9cb28f64e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2417f63b03ecb1e9893467fae5410e950ca63de759d4253b2affe032b63f6340`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00898ed56c1c9c949cbbe89bcc6171d9dc8715239804ab3430d4169104617909`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `6cf4bc60bc2bf79e54861a0ac4534e14e12e7700246d7d926e8660a73d98e426`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `c5d85e0b0ccb69c01b162266081b6c883f794b45aee4c97d11fc1ca4e73a88af`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `d89026e57b042fdf05fd0c42bb4ad085053df5999479c45d37bee82d8df0ff47`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `48f18439dc396ff16ebcc122f333034675a7e902f9471481265a06525dbd5114`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `de9c3a60d4fecaa94c0f3d64dad863f877b6892057ad0b98cde65b7059bc74b4`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `de4465444e273b5f70dd1c9090eddd144250df57789e92d83ba0ef30f458da3c`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `c2a9bc7a1641015c2fbf70656eb5397ee685725f21137f74cbc7920402337abd`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `85c2312a5e824c5681c6387ec61f9d0a454fb8432f6cbe75a258762dae34d55e`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `d983804a1791c317673010c18e7f07e9c81185df6ae9f7d9dcfa2790b61560be`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `02032e392e0566413f747e9456e201206d02e0e99f9205bd580f16a383b53168`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `87b83e5819234d1b9e76c78379a4c43f6d5356b4288b0a96ce9a472dbea829b7`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `899fc8f20d4a720289204206b9fdb33dd94a37041de81281efc3dff109de470d`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The model follows the initial size count and RuneLen dispatch, abstracting indexed writes and the final length reslice by concatenation. Positive out-of-range runes increase capacity during sizing but write only a replacement word. The theorem gives the concatenated AppendRune result and the signed-plane capacity count. The driver checks the exact words and capacity with an independent arithmetic oracle. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L68-L95)

Pinned Go and Lean agreed on 344 boundary sequences and 60,000 sampled sequences on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. Input [U+110000] must produce [0xFFFD] with capacity two. A mutant that clips capacity to the written length fails. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The model follows the separate capacity pass and RuneLen dispatch. The theorem and driver account for positive invalid runes in the capacity even when they emit one replacement word. The control rejects trimming the result capacity for U+110000 from two words to one.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 344 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `9c5e9cc37409eaeaa5c5158a2dde4f3ec43f4a29fa2764700f0c5836fde6b443`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent review refresh

I checked the current Go 1.27.0 source, Lean theorem, differential
driver and existing control. The theorem gives both the concatenated sequence and the separate capacity count. The pinned control rejects clipping the one-word replacement for U+110000 to capacity one. Allocation failure, size overflow and unwritten storage remain outside scope.
The shared reviewer control passed on Go 1.27.0 darwin/arm64. The
integrated target verification passed before this review refresh.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 344 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled omitting out-of-range positive runes from the capacity calculation failed the proof. [Comparison](../../../../difftest/unicode/utf16/encode/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
