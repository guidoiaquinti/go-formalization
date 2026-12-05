# Independent review of `slices.rotateRight`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/RotateRight.lean) · [Comparison](../../../difftest/slices/rotate-right/check.go)

Evidence SHA-256: `8efc05b33af7945cc729bf0a2f30753c7837116241986c770e33897ec9b8081d`

## Independent review, 2026-11-28

The source subtracts the count at native word width and delegates to left rotation. The native check includes signed extrema, and the control distinguishes prevalidation and wrong direction with two and one failures. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3c604faa7a54cb86190283b36b885f22f7be2eb38cc19b784c886802d2c1eca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a766637e4f5b912ae461a5b120e39cc52f8736467055805915b8b7389586482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6406d06baed4755f25550cec299971e9bd84a65d020b2a6b61276e3cb31b4488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e28e85860a0832c142e8463cd7929776b71a1884b47b0213862fda15693e84d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4613944115705477cb4789d345b763bb356cecc00e3fb6147c0150047f4110a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f0be7262aee7baba4a8ccd2b9c42b7c856581dac917ee8d839b1bf4b85622a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093d2be2601a60f7221eae9cb01c41c515ac2e6efdcc197dacb5e8e3ee198034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2727fb230ceec68cb42abc35e15018e91e2bee97b30b70597a8dcad8cb9ee03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb49bcb3528e7f7105c574305c125d5918aa4877d55be94cf0acd9091e352a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb4e0c9b08b40e9665710f7047f3baf82c3e6bde6c742c813a025b8d34e23f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85578ebb0ae448756d7a9bb1a5091d001786a821b8134cfd95aca6cf9be684cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `231b23c22706e2a553883ccca1191d10e9a38e154eebb2b3af9fa874e61685ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a018b871086a8cdea2411de8d8fdd7dfa1ee270f3670be7f4b33505afeb582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `970d70657948d5dd921fba0802bfc9bc326c14332a0abb20ad108ff5d70a60df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823ae6dd9747810560a1e39d27c414ee964d428cd68de60bef5c5414c949e6ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789c17d85509eefebadfc43d09b815dffe04fab97a3febea338c70d0b6376df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec840c26c6e44889f271afae4d63583903744ca32114b2b90f55dde71fcb783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526d6ff79a22a8580ef2881a2cb4b3380b5af7fa96ebab66a2166dadb57b8e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66dc8bce80edf80ba5ebefbf140a2f72ad5ff92c95845060e11b2381c8452939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2444b03ea43f1914c7d3e5b9225805c354653c0f8dc8d6f974ba85683a6c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda6d5d07691b660e489a055fcd3124705cf5053525a46a6b0cb728709fd56a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdc2e868bc873018db4c781f5047915e6d110b4a01f56a70e0961e1dd9fd8901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ff4dc487372f7848cfdceccd90bc38906da3a07c982909443c8d06fdc06e175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41c9c43456f496dee8f848c666d947378548247bb11221f6916e5f3f3b7cd3e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d77c39c875fb07ad730741f5465cda3f3bd3d690a64286c8c7b00490a388de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0af36c247530fcaafe5015e98cb944e0ad1a685b4f8b6a3f55797073b47eab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d94ae3f3d8380b8870c9158d6687acd19f133b60b86f69b7faf23fef6c7189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bdc533d3c9f6b3aeed41c487e4f297b53096c334a15e8e6382d6be8956797a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d825d72572a2580daaea5f72542a3ab5147bdf2db44829b0dc1aa6afaacb3ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4e7c41d48013963ad3787530aeab08c103bc41a7155c297cf6efea4336403aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dbc6bf90d6bc965859308d5c7a740324f9b5a117a35511db2407490210df3bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd31ffd411fba42e17596c7d84000d30e6237b6e4abda6d6a3166dbbb56c13d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb40bb3bf8376b94c29810afed13f09a07a3f1d8dd0985dd53761ac6d24a76cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2653fda2a772a66535c4207afa3aadd40a225f58fed87d50769ce2ae499e374f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a9cff50cee3a10fe08829d2f45ec6e11c79896c4359dc385e15ed31d67bbd82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a765548eb6bac4ba5286b832ce1171d8003ecb7d0150af7cc8147526cd0afaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e466bc48b769bf504b762d8bac0f8ae97b390c901a51420073296ff241e91234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `493d0622897cb3df2e7c58dbdef0f4c094d3a4a9df46c72cf236162a8259098a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c278e2690ad776cf81d1465326e5e830c99353bc3a7b210296900fc8b3ad486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b1e3989509a5b53e1a44e6ad0d4d09ab4a1b7c5e0ca6b9fa20461a639c9893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502a716e4a6fc5c42eab4dd51d7d0c9a173552fede1a13719192a7a38eb35851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d1b7ad0c6c1cd85122e0a6954aadcf29cfb3625c0c23da25e1aab74183ce1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bad9ac3b47120f506b370d183cb1a0b325b2d98c93f719248b292b9c356e398a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8318f1b205ebb0dda2e84f60b9d1a99b7874c9bf30487dd249cbb7d2ce6c31c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91056688bafdb2afc5c2b6ee99b97828270444709af43446f0cfd96248014e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `492843ff1ac06d459a81e038c9eb0648c091d8161af517ab9aebe12ccd02e54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0defb9248db5d981ea58d1fa66503198384a51d313573cc717d0ff14270c86ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9014162092215dbbea0dbc35e4aa8bf7e272943f4bbe24665c4e397cec837db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `262564e4bb749e2412e3cd98715336352d498d2cd2be440c38c6addaadb2dc62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8cd1d6e9f3b79610a4b2fe3aef5305d1847e3c76e28f9c1a21e5fc65ab66b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea49c2f5e3451f2cd435cb287e13acd40e25b302faca2ae6a251251924b2da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a23b4d8fd5b987a88d8a1fb9c2da8f48d75d75c10ad6aeb220e6d329d94a2cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33943fffad0329fb7972f7e23ff4eaa7e9a3b8a7563b40877419639f4145e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17cb2aae8f32edabc9e07dfef7ae20407e7235a49cd1196f0fd7ebf20171224e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92c553e5d3b388ce1d64d3148e686d0b05efbdde54702e7be62b87f92189d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85fce654eb5a0089d440634b4ce9f24b6933b8eb7b79a049050303b5d0081029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc0b3b56f531fb0e7dac058e34a25b69362567dd53f7b2587df88ce01ddf777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d10c4c6dbab371039f66826b94efb5498428fa1145f5ffa46780267c7d28e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72993423e6942ff41591d23a926629b534cb76537f95aa63ba4d5db0b834c892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a376e84ff46362c7dbfa402021641d7d20638a81eda852a730ab7902a78473c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997bfe83deb4e871c5bf5034d6a9f657810b105339a91892ff297f9200f48be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dcfaff31e3594a614173dbcb0d4beb78b6761e5d0767da5dfca98c9ca41dd91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfb3c25277e22261e41f190ecfff52de0a93e1a4dcbb42f60530e571f30db5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c149dbd17e5eb545d71d8aba679401bf73f4b00e7a80af4e158c9e5c6728478a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69316710bdfcc12a42d56ca60481a72d2e83981393911cc1ed048fc20690d744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8567f95b8e9068cff3dd3831fc4978ccff194b9299777316e4d6a6a802754173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045afb1ee570ddeef932d560994d235214f51189bdd5a47021126f0481279ea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdefbce386f75ca969eecfd57d478bae871db4c464af44429416870c8e753a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92057bbc09b6a1a323ee9feee773f565df0b326212569d7ab6d1f941091bef40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1bd167cac2a31f608ea03a49745fc6f078135fcfd2db328aa2f6c698343500f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b643a92a109fb4e4b9a22c6c7fb2f0c8e66c24e36f41154ac5fd568166710f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a6c2fdf7259f4455b88b26e9fba34b6851ed3776369c14c00181703e0dbbf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d123af1b60657e280a92d3e7f267bfb0ad27c08da9fee176ce582effb70515ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c4ad9e9dbbf094b484c336203ffa32dc14505cd8929620d687b63af61ab7a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ae906cc33d036ee91c8ecf9c0e6b682afea564615b7a6cc7f44be8588ab459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6fc532737e34814090d022a2334a68fbd7f8116e6ad2f5ce74763809b72cd5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c560ccc1fd898e98d34e24dfaf00f9a59e9b5b7be318e5def3ee9eb7ebf8a1dd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73970ae99d4215ef7d5a9f88909898d6168488c076f4af8a268261b8313086a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `806b35b5f93f7625939ae5036289a85bccf98232417e20b7b3f65c6957cac254`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9415683cf07671e64361dbe38907d4c884d56040771cca5a4512d6224e5881b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44fb3f14a2018377c947e02a26cca0a204c3c748b452ef5ef0a02a17b195dfcd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05e67b6867e061d0158206e5186891fc5ae898aab48aa8f2d71d9d5206387a46`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a47b159cfe7f748a8cd7b5b4244c2540f3acb27598d0ed7492b94ab87cd7af3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e8738086252fba0997186e7edee0262be01eb518ced953ce8322c13bc8f43d7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3fa8cc7d27098419055199ab210b5474e6c5d108bd363c70937423221a6945a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45f9eec08f8992bd77fade495f66757ae5e581e5865d6a9c6600b06857e9c14f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77f9c2d53c84e5eea291b11f8cb17f5d37254ba07cbf1c037edf3d76714b3b6f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acc0ed27bb53a4273b5ac971bf86f31131e6a2103dd9291514d101863d473657`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ca51200db12f5e1b88c710532882b40d45e6d26b31bedbd54b519445d44af0b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d0ffdd7b2a5d9a8a0a743fa57396a6549687f4304f61177e7abee948b28ec6f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69c33b18b47f044d13e116aa735f2667bf9ac25e827742a6650744b7552be7aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81944fcce809aa3f4e8772c24ddc7c1156c3451ce801450a39ca054c8fc6210e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71e76aab0e0207cd721dcb824039614e540caec1c48522bc0b0157d76746d162`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b86368efce214037d5fee5e9b2c07e64413cce7ac17988e027227a9b4ed52fef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b359fc8577e4109cdc5e81b4e0b47cde62340ca8ab41ba985b76ef2f3cefbfca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b07db336ee31bd798ebc8332468dbdaf6bfeb4e429bbd960dc7ac0e6e1289d2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2515fd7cf6bd612fd84a6be2272a1af7ba43a1947721fe71212f61dc02e7c85`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b3a28a6064de20d1074312051c0c59427069120eb4c9de3e6b726c1c30ef1bd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec2c016d203177a712e6e18b7f1932129a514db66030671f0fc2a3c21f32c0b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1ef5bc7485e440a8885eabbbee527770ea1c1898a128ec5b2edb3b6b183e6ab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98477481a34c74a809c31ab1914947a890d805da2c9447b6af491a7683f275a7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c3ec171f592d51609224e47fea38394f97d4e7507dfb0348d672a1a497d21a2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a4c243d6fb799df0de5a96539fac4b9c6a61e06f3a0851a9255485d72b3516d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47ed05de0baaf4b88ff122778272b0d9022baebdcb11df09a4d0e5c95f933f3c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f7199e7e21b47084c9a9b89d95da14ed65c7a9e39444121b855a1abc8dce1ab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12fe15b59311f6f3a722159728a0e1e566decea57885a71c41fc000010f046b7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `603ae1e69c787a3da6d3f134f6c1daeb9f93fae8e04338b7a235c6d3df64cb00`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fdfcf11a4a4629b0aa70082d3a818eeb03e84ab2d4b75eded2907c02db597e7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f92af393ac24b9b7ffda5248f15f1d14e3931c36f5264c237f2cbb98eaee6e11`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b4b40415ba75cec3292d1801a16b371a762f03ac4c9528205615f6c9dbf95b3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef25b41bd544b9252cd6a47ec3544f831b683385628079a2b974cb45c70e00a6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56b4de7a525af010f94052c5b165210280abd17686c9398406af310c2fa72aff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2aef5df1aebb6f523be121e9bbd0f732e8deeff75a31aadaa7bea945e83ebdb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3098363a25a3df25b531d5cbcbf9ddd698e2b83bbc27dcbccedaa8026246ca00`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14d6519f3e2bc4042622455712ed2936a697aaecf785e113eba10909e107bad1`.

Go computes the left rotation count as `len(s) - r` using signed native-width arithmetic and hands that count to `rotateLeft`. Lean models the wrapped subtraction with a bit vector. For an in-range right count the adjusted count is representable and the proof gives the right-rotated visible sequence with spare cells unchanged. The two other theorems give the original backing state when the adjusted count fails the first slice bounds check, and the prefix reversal when it fits capacity but exceeds length. Runtime diagnostic text is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L445-L452) · [Lean model](../../../lean/GoLean/Slices/RotateRight.lean)

Go 1.27.0 and Lean agreed on 18 boundaries and 60,000 sampled named integer slices on darwin/arm64, using seeds 17, 2718 and 65537. The driver passes the native int width, includes the integer extrema and checks visible, hidden and outside-view guard cells plus the recovered bounds panic class. Its oracle calculates the rotated positions directly and checks the partial reversal on the second bounds failure. [Differential comparison](../../../difftest/slices/rotate-right/check.go)

Go passed all seven independent fixtures. Validating the right count before delegation missed two partial reversals, including a zero-length view with spare capacity. Rotating left failed the asymmetric success fixture. The `MinInt` count on a nonempty view panicked with the backing array intact. [Reviewer control](../../../difftest/slices/rotate-right/control/main.go) · [Reviewer fixtures](../../../difftest/slices/rotate-right/control/testdata/review_test.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/slices/rotate-right/control/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
