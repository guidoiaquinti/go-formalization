# Independent review of `strconv.CanBackquote`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/CanBackquote.lean) · [Comparison](../../../difftest/strconv/canbackquote/check.go)

Evidence SHA-256: `7188812489fe3d0288f50e9fbb4581131c90e22d361fa11030c50b0a7a4c0353`

## Independent review, 2026-11-28

The source and model reject a malformed one-byte decode and permit a valid encoding of U+FFFD. The twelve control cases reject three malformed-replacement changes and one change that rejects the valid rune. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `78441e047fc2c7d490dce891434797e160768b5ec340bdc9983dbea387f9a5a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804f97aa3160ac0a3b0907087b324d63f278c37ba7eb76843fdfdf4376117ef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e8e493e594c6e9f594eb96c083a757c08a77409004b4c786fabf7e6d3e464f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8020ccc0443513863c7647a0476ac2f531da57a7bd85aec0640942aba22c2587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b958462dfe0792559e1d2c33c21c739144155bdf46b0f508c98b0f70bc514e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2919acb4377d7d6b64fbadb3095edbea10c4d90632e4166e6627b2b0983a7cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2dd33e023657111bbc97a722ae4cff23d02dcb695a98349c466671ae9be1e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35d8a41437bf3cf72a0e028bd81fbfcbd7d0e82f9df1faa6d94b780fc925824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `601de48a7c8ff2f4105047196cec0513d529d0a1c9442e1b0ded20799e306920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ff3ff95ca0f181b3c2a1fa16056d4bba4a920fb76f095049ebc5cc00a2a593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de6b40f66a369f42c5f3ec1f10c1a3f6b2835f5fb57be674555d44d0ca09c5b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2c8c8fdb39559dd97f3fabe6a04e9c6f8a9aaa6e0eb0ef4b025bdee5516cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2337b29650ecf4aa3b5e92399a61b5a616e19264c32768bb87eafe141b25921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3801ffad6837e01ba0acf00da69c9c1ec89f2a036c6e678a4d072804f205a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d6446e2ffa3d1a0718636817a7aa151440c8fe5967f10dce3789b3123fa04b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8efbdeab8b8e6e07649a6a234d9de9cf8a26fd14486db6eee7b13e86b16b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f4b07498ab71edf92fcea761133a6a6d2767413c8d270ad1043016515e5d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46286fb32f98f3088203c30ea063cfab240b8e14fbe519828b543c5731a5bc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `717d51d2854993eb1a437ba16583423669dc2c9c66fefe971bfc37a32464e629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d873d63a1fbfad9ba8f3d2ef72df9d08dcafd059352a0d90fff378e493319a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c267f2f820845ca2b79f68e982b0544761e932068f35b02aebd5a0e0cc99aead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ba359350bb9bd904f31d9ca8dcdb643b339e5b0d8c94e16ae734a9b4381a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae2e547dcc73d584d90a1cc93a6b8ed12e1c1a91683b6e3effd9f3647060c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9c53fe099c220b2ebbb99cea5f5beb4b814b2b2a6828622b4b712520cf4cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa45a327124c0dae13ed5552c691910099e114e23bfa79f14806c1cffb87eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ffa48e02d936f25fdca4f470bbef5b0a28ded6c6502291beda39fe3ecdb98f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fbf66389ab7a6d4e7ee95c8364deb3b145a486cc2db156007657a6137fd30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b15687801ea2cdd5bd47c8426623647b6651136327e54e7d8001c5d7721218ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b63f15f3f5e5f38cb93a33c3495ec9e7ac7c446addb44463449bd5d5a60c9dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2e60d09757de41db6d2d5d730664165c7c34dae0b3267f4230173639ca6225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5e9c547fcb2a5e6260d414eff460fc927bd6c98e4091f738f5b0d8c57ecd2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f88039f49b5abf1a2064bc19683fb12a6eed9a3d14d407d65b898d28aaa43fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527537be7aa205792501ddbb06eb9903f2ace9ebc758a855954e7cbdbfddbac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae10d07203014fbca8f5eae09523e8c7c2a96c57ebb95845e1fb784f142f5d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74164cff310ba4661d288500ddfd52a6ffa66303c2294d8fb83401a5ee13c344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7aab4143a8b819baeec20cd5cbe332b19880de23cc16fdc6b240cca6d2da72f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7449b1726df495ed9e6a99ef8abf32f46abe1392e77781761f077a7a9ad234a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `655071eb53bafb9fa36ed0f22119a5ef528632293c7ecbeee6b8a5f8ec2685cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecc56e800538914d0d3993657103cec3e35afcabc88ab44c9c1a8499f131eb1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daea84984af2936f0e8680974382b4a3bd18491599ba1fac89ed72b304a3b0d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36a15c4cb639b3dc6c61654dcc059af864d6fdaf8fd233c58a82ce173a0932b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c274bfeffa4d1f7ddfdd2680af63701c258889da11379783e765e6922205c160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c90aab2c1c62b385de1fd83e80777c8960876aa6911bce5aa1da77baadaf2c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c054611ee4f5d345878ff92dc3fb22841b6d3eeef00af03200ddc268ab4bef0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00c3c97b5e8c377164028349dc394fe7df65debae0ff685b8be9528eed62021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0919906b2d78893352949ae4237ef41f5613dd4cf95ccfe25b9afe878819481b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ec27f7784ed5aef9f92d99db1823e3946efb3d677e66c7f3e65913b7260dd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcceb8e94ede2ef7184963d51d40fb27ce61af2fccaec917159a0121cf49fd55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f670ebb4eafce8f5f4d3e5d80f63bf04b3b791cb4f80b6c0a7ff992356c2d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91263cca69bbecd29cadf6ccf86e300654bcccf732b18755382b720135925a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a738fea0801676ac676747d75ddc709b706bef1ff8a0fa5f5d06846e7b9039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a274f94baefcf78c1143b3f93338d701bdc44d3efa448bc2ea61c5444ffe3b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5f0daca73e0efb2450f7455f53baf22159c90111b507ac305f95ae92e28c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eef2975606440c9d62bd3f0a932c1a948cf565f7442f077706b67f070e8b857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c5f12fa090fa0eede71386c4535d502b44fb6a3d4991f3ea79c39d43703e38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c1ac71996496847498de6d9fe4958bf0755d68078af87ddb8a5e262ca6f56d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5b6bebf0bd5b9b1127674ac5c7353fdaea19db176366abdfb3a62bfc6e18b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d95cc4686ff282e784bfb0c75df06000748249b0a33fe5f7f2d071fe29a94d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f5d93fbe4579a720983d2b57174d00aa2efff6f80f01a82ed400a0b1ff750f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2864c67e3156c4b1e1e9ecaa2419972b91c7697532078e460e162b80d881f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36c9305a721ebf3d36c713038f7806fd17cb4ef204812ee5d543ce11e0021dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9156adc2669895eb8ba261391e4027ef44fdc758792b9c793227197d064c143f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b31671b96d4bc346f0a6a32460dea40a0b71b6e2e1cca6c38f7641edb6ba08f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69d3f6cb6c16cec539b1c6477c5a84e3a1062f6632dbd3a954b54934b38ea8cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705b7942bff4d097a2ca9a8aab7b61563b70b17f80f2c36512a17f15e8afab3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69484071e560e69675d67643db2f0d090b8cd6344d7adf76038c62dabcbd00a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01bf7cb5d27daf4afce6fc916199a2315b5adeb4f9dec72789e48ece89c97c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1761636b0675585e334611d6b42f89cea958cf5ce307ccd7d0f01a85b5d36a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c889887c6c9cec0b9fb78f3ab20b0a49fa66d22cb7893d7adf0ceb77e41f16d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558878e4e39a63127b6b76d0c8497d74b84ade937faeff9f3b7c5672050e80cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a7807b8c19d17d1ba6c18582f766d4a6cd3b9d7b10bf14d31c35a49c7158fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76513a5575511f72ac38f55ee41a745edb904ebafd1981b6dd3f4ca8f7315060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83838c6f32ce8b125ae1b45ab85fafd31a90ce52677b6e1218dc9dbfd82e078d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8f9eb7d7ac833902e587fa0ce7b6d9e034a055e51053db3e405a250ce9ee88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbba686687fd2cb5f424e1e9787a671ad4ba2f57ce7b0d6d7fe91d0fbca65fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ebd756080d7ecaa65d40ec9b00808222c064b268d93d3b93a416099714b949`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7244593aa4cdd53b62e9e996db95019e15da318d802e441f8ba1f57e918ea660`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bc670be7ac468e2c2337f459fe0914f887712b636365ed6b51ccf0762f68339`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14e903acacdc51cbd6371bb62b19ba3e610f60f138736d91aab9b9da482da9e6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e38aba9e4cff0c73cb7cc09f7e7d0df5253de24afdc1a205fcfa5de7abb5c886`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a40329e8caa33ef866034fae795a26bd8b0d44ef001feff7d173003ca950ef4`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c36e18b8521a533a26281cb50598d8386c594e7f57f20c7c4b50784150b832b6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5859a00f8ae55951daf65656b7711a4d0771368686cfe92365cb066423ff676`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d93bf1866eddd06ab52be2ef9d7b8e05505886b0aef46a8e12df3eee2ea765c`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2962de20bdde645d757fdae7118025241c592998841cf2c2fbf23515d580f84`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `746466ee01af1ea3eb59f3e71d55630b3f55b90f8e548bb5375c59308bec1e07`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ac5e83a79021d36adf2fe07d0d36452405c39d4b331f5c822fd69fed11efe4a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27588415982bb220c27eeac5e2aaf3bb55cecdc146143d9e33a408117b8c9671`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4ba4e3beff524600d33888331153409f1c046c62d7bca5cc9a3aded053387ce`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5716b8697567dda2efa57fd8ae08de95f56a10acad668590106c5e84d4a63f72`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78eeda5a5d2ac6b96fad0b4b0b8306296ce6b35ba3e5529e30dca5c0a820e0e3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93756742931df5533c393369853c7a56989c28e0d58f84786c38cf37b48764fb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `edff6a8ad313e68561f8c60c874294b938f8a4a468bef36c6847b12588297772`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `400b4379ed2cb90e23004f77f41a14477525bb0ed49d60e4266316a110237bdb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65d6ac71d88c1bb08ba187aa359111cc24ff76035dfec4953e6bc2bec4877e01`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04cd0b2a2ec6cfb36f0221116190d5957fe0d52444d6c5f9ad88285006e96128`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ed7aea1afee1794022ad4e8c2afc2be73f841aff001e9da347ef04e45eadebb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49616e0bc982da786fc08e0b18d2f3f4a128a6a6a764360968f5b8aefc85c5ab`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `192bfc4cda3ffa9d46a997d7a8bedda0619f8b8341bd06852e03920fff6ec9bd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2802b1c1404a52c67f0731aefaf11ace6f41e4558431f31819548559c61f31d6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e367bfb68dc2cbfa0dbc90d489114cadaedf0e8eef172b8a6a3a11987582b437`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9de45765ac1671b1f5a6e7372e64db33674044905ba2312cf157ea120dcf1469`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61114f7b24f84567a349fc962da3b4aa8840316e8f653a3b4c2e7cceabfd0b65`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de7fee8d4e0ee04a864b8594a8e387fdd6186533f200a6b4ccdcbad03f816157`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30a0cdeecc8c26d00a52885c3c780cfb506820ed438c43e695e6e1e27197729c`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `777e10d26a0e803bceba9fc19a28c155992f197aca0ab51440d4894e9d1126b2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71266e03499d314f90f4ab1c52cd6093b7cb6325f35e23f5a71199f7125f3fdb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09672076352b0f04314a9893b370f2043cf7877c50b49d79b767860486ec7b20`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28a0cb3ab558b30ada76dd937d444e3d85e32f1f902ffaa72a5d5e5f9e5ea9c2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eec0befec0f992b4851f5836064b22aa6c475380586370cc394144fb13b0c88b`.

Go decodes each rune and rejects a width-one decoding error, BOM, backquote, DEL, and ASCII controls other than tab. Correctly encoded U+FFFD has width three and is accepted. Other valid multibyte runes, including U+0085, pass this test. Lean decodes the entire input before checking the same character restrictions. The theorem characterizes the result with respect to Lean's decoder. Cross-decoder equivalence is tested on the stated domain. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/strconv/quote.go#L208-L226)

Go 1.27.0 and Lean agreed on 272 boundary cases, including all singleton bytes, and 60,000 samples with seeds 17, 2718, and 65537 on darwin/arm64. The wider cases exercise valid multibyte runes, malformed encodings, inserted disallowed characters, and arbitrary byte strings. Run `go run difftest/strconv/canbackquote/check.go` after building the registered Lean driver.

The shared control passed twelve fixtures. Replacing malformed sequences with valid U+FFFD failed three, and rejecting valid U+FFFD failed one. Run `go run coverage/packages/strconv/controls/QuoteUnwrap/main.go`. [Reviewer control](controls/QuoteUnwrap/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
