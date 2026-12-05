# Independent review of `unicode/utf16.Decode`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 1,112 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/Decode.lean) · [Comparison](../../../../difftest/unicode/utf16/decode/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `096c12d04a6eaba1fc25f8c3c5a4235f53f0d2357f00340cc484fac68bd851b2`

## Current revalidation

The proof consumes valid pairs together and emits one replacement for each unpaired surrogate, preserving order. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 1,112 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `35addc5e181f3a7f12aa4a2dd1656c5e4f1a1dbde45a51d802ca02d7a5de77cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96ad90114d15caba0b9c45fce35721a81d1b136ff31303dd63eb678a30f1849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc05f47d82ff316560636915691264d9b7f94f75cbaac1095b063e46371cf03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `811867d0f2544b32f0d2ea004501509b107d410ad2294f76f3ed8296efa02968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e2a0deb4bc3afffc336fcb0e7e718171bf4c7b751b6a1badbbf900910117cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67c8465c80638d1154d54d76c2ded6ba9ca26d0d3e4eda3be1d5f80acb0211a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fec776b81af00162e942bacf2bf29018524658c9506c67042399b62c339cd3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc35f3539a09bd245a0eae0b38cd58448abed2d0eaf6ad9bb705014228fad948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed2df9af16d8b3eb01cf2331a053ac3aecc8e425136cdf956720c6d74d7b2a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0849853ce8b1f3f95ab8e3be8c71a549cd148852d2b55f18a914fe4cf2556f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9135c8b9fa5d05edc51f429880b5b6adc9854ec7b567ad225f7d6564b5c185d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfc4e01e0d6605a94c347ce970bf75f4d9b67c67f7a9e0a92464adb38eb1439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35fe7dad275a86b7e4a8dbc03bf9e7cc2abb8a336b1e66ccacbea75c0b7a03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a366580ffed55fb1f44ae65ae4b42f784f1e24e8ca1cc23c6a44bab2d88491f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfcfd1870352081fbcf820ec02a7bd2ed55231d7af096a8e04fcba0e1946da6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d9253b00ddfee4164a813d60498e1ed046d427b3e0f97058881b6a1e026278f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2208a6744317be8500fe1639411405313a4b8ae7bca43d3744910830c257e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cc4e827e63c4e6ed28c01db534fdeb0408a496b9bf4e7579afb2e26c0906fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396d4f750d21f03a675ec4d5bd53ba9f00093c302bcc838d178e3e074dfc9e37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b625d791538cacc9a8bbd11d07a13122614e992ddf43417d7733f6b235fda788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db0d802b6569d5ef853ee2bdaef3fc8e84ef4c772d399c7d9062422f7c363d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16395cad786a226c6d7d48a594adaf45621df24d4d42e48c29a52cd792b21bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e012a34c5d84d6e5e7f08ffac109f4ccc29a21f9b86c611c13750647d54c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec53bb2c9cc1bf7221834f7d752611ca8e166d15c5c7d679d1b2be2f029a3843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05954c837abddcabebb797fe4cb95c815f2262e28512fcfd581b30df93eb561f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6e62a1f333bbcd411001efcb5f9c7e3a8a53d59006b2cd79a70efbdb777289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30602037421ac96e3ecc0c747ecc3181f22952ea949ac84a0782fffcd6e8fb17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1b7d7380bae47d50e3e41ad6122576b91d9aa3cae83ba8604c5e6653713df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a962d4233be54514a457c30120b55a7f0e6d583e81f5aa616c42271fc2bf3a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7afc528ac6b332716323e09c9eda0d47be2594e4f257cb177285df256a4c86b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b883f23a7ca718c66416c6e2243ec864d5f4a99bdc6221f214f351037c2a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe01248c9f9c983fa9833fb946541b5fcfdda9de826fcdca6e92861b13a7769e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37c3635d8c809510a799a0fdf5543f0ed8adcd1b617b369105ca3dd715411bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `589877090875effbfdfafbda62bd92d484dbcaa33c4aa5b8d64db70fa6565ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb151734e03eaf2ce487ee190803076b3b04b981d51fe4fbef6b24a1065472fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59624576351c7b2435025d3ccda044e6ffe504a62d3faec958be2bf21565512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345d06052efb70c49d0fc2e1b9718b3d4ff14ffb2c20e3f28ff72f944fec396d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c022351e9d272970c424b5a004cbadcc95366ffa8788d3af88112c4a589a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4075abddc5d9bab016f740e481a2341f96e08d923a60757ba9ca23cc52991bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89e43a6d9443537242868c5579895d85f6a644a0ee606aa0a9b8564d20cacd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ebf33872b9a26d2c44e4c869bc608272587e55c2e458a7535f410edbcffa8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a3d2bb5a84da2d6cf5e958613d6e786dd36a0e8b61d3b451b35a9491cd25cba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e36926bdfb3f0622c31fd1ead14fe176c2745c4b1d322a24717c6dfdb90f70f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aaf4d79ce2cfe6542259d204062be5ffabe2d17d77c278f7d5d98ea4c689f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `853b33e9b930c44f9a0e14a3ce722ffe5359b5971679efc57742af458a769da4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2671ea8ad4b3f0b94c01107ed21ac50890b2e2c0bbab008eb30c9029e4aa6021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d210fa16d6bcf6c91dc7af5c744707a1883ec2f321294aba9b87ccfe4808aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6399029675e2bb30dce27f4c93ff6972262dfd9273d457b32e9dacaac292c2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028c679ff025c2921628339252904d3c18bdd52149437468a59d4505de3190fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce36fba2e450c4903a33431fd1985856564b50281de06b60c4a210310634041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe5e3fd85bc4d1fd16ea0bd7b8bc96f661a9b285b75e16c5127a748d853c193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef22358e6e5ea654535ba11d8a47c4fa1e9d253b4134b4f318a8ee036b0a4bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc8016cf3b0e7548ac6d5f200188629f4543bb47a09d5ee40c27777b8ae1732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8aae6e3d9597376a63a89db81ba249ac5d90f87c0e147c9321118b0b2c7fe53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c33710884ecd8d0db3b4706a5b71e7723feed22f59a42ac696a6c4b14396b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddda8142a3c664d9ef45b44a26ab5929fe10882d29885923cde0f5e07770d64c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a8cdc2c67615ddec4e26de87b702a9537cde87b832600bcc38dc4dcfc2ad57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347da0dc1464b8a5d7f2d8d68f76de2b3c2482fa431dca0f96c2520970dc8829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ea8a7a000a28935b0736398eed0e8b25a6badbd84463b975f303380c3b1694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac2d9f5a38c9a7be13be509caebea6159d15d2589fc2fea773edb0be25fc204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce721d0ec0a521cbbf2c27ab4921757428e3ed75d364f4854bbf0c7574beaa2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c000632bc54044d2e592e7c77f2396771ff5723e741ffca67a71eff8890c92af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9da108a295033f86a5f057bd090926d25d74dd88c2d8261afa0b1eb8d21f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc73fdf28030182910068aa7d703c707d94086c35b87e9a2e942a7fa37091adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caf776aee330ab0007669709d8412bdbc045e209eb05b84799211374d9c5a776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5675b50d75d023909f2eb1406bcc5380ca0afa4112a56d982e495d8192b8b3b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584d91dab27d32e4c7359ee6d07562dd29ba957b6fe3551629c0ec8a2ec6ec7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e6dfb60744bf9e62308f7badcddce9df9017a455a19ad6103d87bd1e205bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d05eb014029800e907d2eb40f104356689e52feb556ce0a004626022dbfab9d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ffb448fb29e7dcd673e24ecf4a6f166a59f40b97d0f51565ed2383a7e0cd06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826205a2e6a8b0fdf725bc104076fc45daa7c4e799992b0f8ddb598e1d696cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05981d4803fb6f59eb770c8c0dc2cc78bab165364bf808b72c968b24204989d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba24e5be49c5a9b299c0b0efd1e213464dc3fc865bd3fa6d93382a381018e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d36e6cb8511c70890b5c27e1a63f10930c020f6159e519947b176d157cfd560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8733ba0d56c1bffd61ccb1cb633653e8bf721b2748c4d25b6c2b2e8cdf258104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd943ee18ef816469e36ebb115632252982ec966daac5ce10c56e9e96eda4d4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d87fa4637c8902864f36f6d7b686f81042785d25b344a3731af5b4644e83f1e6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b003cf0355a9ce2a4a04c4d44f8d928940429c583eac9609499e8750ddb5f8b1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6308a4e36a8aa595039a4e9b37f70051a4e18574d3e160b6f8349fdea9d1d749`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3c1c965bfc9d4fb0f39169f133aafe9e7f8a215cad6da8cc14b89c62afbf8eb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cc209203e3c07455e5b666e01b87594e0b7767cbd5bb8791b452a9e7c85d7be`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0585d8b9ed2835b317bc7469c7b19daaa2d49a4af3cbdb2320da07f2ef64e178`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2b060fb32951e553d76a9cf974d80fc313f7b8609edf15194e4ce04004800ce`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64ad5cdd676e3c597c9c519ca8d7676fdaa8eef815cf29a2afbe08f1979698c5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67d2f32609fcba0a8bd0e92eb3bd15f9de5d8755895fb19df04e3115e91cce24`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62930b04166e378817f9303032af8d7d643725f883cbfe66c09c64b6a79eda7a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87077c45542be01bf06719076bf4399f969bb1362a7e638398e1f2f0a738ea51`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4b663cf20b6fe8c7fe6f72af2a8b3ae0d523410667102b29525f83ed0ad0517`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `026af144bce729d6ebb5280eacc1d767bc2be84d3e49e148eed37a804d4178dd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7782a79a446f5b65d9d3e4f11c04b0ab08989a77cb0c36ba221e597dd3f2e4e9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b9b7e20ff7fe75d8166c33377057968c826e1fa1339d5fc01089b3f7acdeed3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19735356187ef4295e8a2512e9bf884adeadb1846376e5086edb1408d09f447b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17dd3357821a112efc298e9827d17c900670f37435e5bcd3e2c3d2d6be1a8bc4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `065afa7d2ce69dfce2590e491e74bc9fff910cc76d21dd89e4d764c223165147`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `548e69c411afbdc469c73f265f6a5f545f8142cab8f7d5274cef609dc772c69b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d81101b38ea78e76b07ca90dbde591cf67b9c612bfa96d0048762ab69525be05`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5fd8e59316a436b720fa769f43cf68fbb22697f0ede42db1d86b8ef5277d85d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a72dee20ab04e02aa51aa30063ae6aef3e4bb5da02f7ecc39d65d6b04d00564`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ea966b271342c9d0e8762c3cb7a3cf26b6b221d92d9d6c183e601a5d00fb747`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c74bebd56b685430ba7406c5989e0a3642b6fc9da579623e9ee281affca701b4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f85cf7f0e96a6b38de3b23bf67c7ebf9862405ff786ee999521d5d2c4ca5a8e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02e149b80c98092e03eb3281c070118cf4a41ed2256e73842cf5178809bddcd8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `631745749dc9508048740edc512aaaed98ad88561c8788addded25cfa29dc225`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa7cac88e34f986e0b040afcb841d613dc5282db86dff93469d2615517427ac1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `893af25017e347a95eddab1fcd2fb0de507d37d91bd83c0dc602412b8fce186b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41c38e2761e06ec249a1aaccd1b4742798bbf492f63b14e093b2a013dfc5211b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e518682fe4e715a33dea28d7a00aa7a0214f0f258f4537e4972242c85920e3f8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6512169dc9f8f726cb5055dc30856ac3cc4090ac73a27f4f865c11ee9f49aa00`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d39e802b10169c4a2d54b2f44995cd1ae3a062038178d1c16430ee5168a5d758`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256a42f53113c47b0c7bf460645fe28d1ac0416d0892e246a60d2d172c06134a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2408406d2e14acdfa79df1af42686cfc7c2ded62ab7eb470a474815f48746329`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b56fa30126d3d9962437e3e8d0dc4afd5233f3f4fd87f7d0137ec26c0f10c763`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b4d92a7f12b1d4156d00c4046414cc08a27d365691359f0c1b68bfc1ee6cf9f7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `96817980679612ff1a5b47e629d188cca696e75b099a91bfa626e9f35f04c4a0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2440dc455365d4c8f7c7412f84fcd26605d5df8843b3a83c674ac60dadd9b497`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9f346fc214c7233353cf0e94395d84e177bf55c96fbec1d195cafc11f95f895b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `db194ce7bd175ba8c6f4f41f2fc33f45507ff994abb05b7e449126e5e33bf8ee`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f0325126e9cc89011d9cdd4bd29cd5c5574abae5aeb6af3cdafeaba0a467760a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `507d6004a3886d8a3b91c6064945bb63efa5bef1447826e82bfb91c7f6ae4ba6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7fe3deb316db657ed78bbb9bd9ab16c480aad5b62a68eb9e96b8241c14ee4892`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3f15606b081ef40464ccbb70aec35093f72a57faec3ae256520cdf7b2b1af237`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3f756cf214b4697e1104667f613d1687de2cebd48214fca6dd7bd4a9d8f8f9b4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `039d5903d510e4aca0dbffd1fbf2b304ba77faef9ef08f027821239af23fdf88`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b7e5d4615bcc777be1e930a7d50e69b358868658d05c14e0c78b3c64d7d5908`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e346b2f788e4934a2c2c5e6c57f246739981d8cb667fbc4a19f329b3b69287f3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0cb51551fc959c0b637ef3fce4c53d86cd51e8a75e29697c6708d6bf9eabf5a4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2cd1f2654b084983a0226fd981ca86f406a43c603f7d6c4aceb767e479093f22`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f1128a65498b0a3e4e87a7abd8412d95a7a59c26a1521e6b238a6b208e1b5fc8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ff3b8ae77fda59bfee70fbca22947262581f540d7e610581578ff820aed2234a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c61421ad84be9f5ecb9f418cc941c22e0526a27ce6f289e970d25d9da417721b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `acd645f276c9207219eac30afa8b16d3bb32f0fd3e7fad4c7636b28d7920cf80`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `399f8acf9d223a53330ef64e8c1f981c14f0258beedbc4f07c8b909ea6b40404`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `a075622b0d1e090875c3620ee6128ee0fdac29f3a99691811a97921542008b6e`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `6bbe6bdb8f828dc3c979337cdb8e056f533a15306b4b654a8859bb55456fa330`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `4bd0f805dbb6dc0f0651a1607273eb25dd85f7816745bbe8800896983867fd01`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `ddd0642dc363877a951811b29c2e1951ff13409e504305e4f7a750a2c285833f`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `57cc86798147bf2505f1eecf15e5ec609577a54c8f04c44c3ab3896d391cc056`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `ced362ef5eebce818b1caa47e1f69a7d19fd12b8bc84d11fb5134fc4182d4e5d`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `54bce49f0663965aaa826fee3fa31b6dd776117c589e1075039050bbc6aca04d`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `d63551c0c8ffbcda9d9ebd51e73b4f116720398b6619a4bd7b79c43b20c051c3`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `0c905d61d69ceaa338f79bc47ec13b4e4445659804ca10fa89bcd8aa371b8432`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `14576f5b8de00b27759bf0a771a70eb705408cba03474d3f2659e37c131e8c56`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `69f252cf5e609a7b43495f733596a1615750dfc138ff214f0bb8d732c4b751ad`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The public wrapper starts with an empty buffer. The model follows the helper loop by consuming two words only for an ordered high–low pair and one word otherwise. The theorem gives the exact recurrence, which determines every output by strictly decreasing input length. The driver uses an independent arithmetic recurrence and compares the complete rune sequence. Capacity and storage behavior are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L114-L144)

Pinned Go and Lean agreed on 1,112 boundary sequences and 60,000 sampled sequences on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. Input [0xD800, 0xD801, 0xDC02, 0xDC00] must return [U+FFFD, U+10402, U+FFFD]. A mutant that swallows the word after an invalid high surrogate disrupts the following valid pair. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The model and Go consume a second word only for a high-low pair. The recursive theorem describes that consumption using the surrogate block quotients. The arithmetic oracle checks the complete sequence and the control rejects skipping the high surrogate after an unpaired high surrogate.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 1,112 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `1cf0ee5dd0e00651df4bfd0f1bd08a85b7a4d81f74eeaff42d5cdc1cd30830d6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent review refresh

I checked the current Go 1.27.0 source, Lean theorem, differential
driver and existing control. The recursive theorem gives the output word and remaining input for every branch. The pinned control rejects swallowing the next high surrogate after an invalid one, which would otherwise destroy a valid pair. Slice capacity, nilness and backing storage remain outside scope.
The shared reviewer control passed on Go 1.27.0 darwin/arm64. The
integrated target verification passed before this review refresh.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 1,112 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled consuming the next word after an unmatched surrogate failed the proof. [Comparison](../../../../difftest/unicode/utf16/decode/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
