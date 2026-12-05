# Independent review of `unicode/utf8.DecodeRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `6d56d48576b1973633ce0c67e071c2ebd4301f9b028c73cd4c028ef6a144432f`


## Current independent review

The theorem reduces the slice wrapper to the string decoder on the same bytes. This preserves first-scalar width even when bytes follow it. The shared control rejected using the slice length on four fixtures and collapsing a correctly encoded replacement rune to width one on one fixture.

The comparison passed 65,809 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=DecodeRune`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRune.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune/check.go) · [Reviewer control](controls/DecodeRune/main.go)

Previous evidence digest `6c129094e4b11a25a09af82c8363dcdfff5fad3b3cf4da1f0868a6ee2cfa01ee`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRune.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune/check.go)

Previous evidence digest `4af5d2f6ae43a9073dc25b1f7eed5c9ce94ce8a0baff3bbfd5d4222ea1df3f88`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7fe10a2be36bbc97846d9c61eb1d99c90914728af65aa7c0e133aa801ea5637c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `73db9c9cf0d0b42c30b10e323aafd8a874ca7d60750536e2e62a6750464d893c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b2d85ca843bdb005c3dc24003208bd5bed5868ab1c1a0a27cb10f1f133af4bab`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `2bc5e56d4561c0da916765627e3f0d380492ce211a36a0fb15a432304a210370`.

## Independent review, 2026-11-28

Go reads only the first ASCII byte on the fast path. Otherwise it delegates to the acceptance table and combines payload fields, with distinct empty and malformed widths. Lean proves agreement between its slice and string outcomes. The independent scalar oracle checks both outputs and the controls detect using the whole buffer width (4 of 8) and collapsing the encoded replacement width (1 of 8).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,809 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `b07e3b1e722e377233c93eb9b74ead40e349871709398db162ad9f6aed90fd04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e26042cd4df65ab8415e89b2d7d93d2e03958d8e514ba14fba46ac845e35482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33f0810f21941c7e241bbdf65e39091d4df14a495d0e4f1eb8dd3e20d2910c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99c265b03b28986dd4145900d46443828ea2d2c552d3d5d7577265956275b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b38176102c9a837834cd6e1631468b63e1aacc3382963e8bd4f42851be6a491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862372cd1a182218b58a96f9eaa0185a1ef42d12f5deb29116e6ec3ccd4621f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c094583e5a49417c37c22086cc4f83217de838e45c8898073710c4e3291df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861bcae094d5cd25f7616532d7dad0537190e75814c258246d960c9e2578a7a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8ae20a46d3752f3dfa52415a4ca45fc4957ec09dcbfb1e91540d84596739d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1343ea2f229d8cd3eed7694bbfed89cf2de4b1be718f5276a70719491c8945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bf1355bcddf87630dfed103042ca37ece8dbc572e7e6ce805b94ce22925b66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607fca95f04caed5c6f64c07cb3b4a032cbac5e3439869102c4c6a060e287454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c577fa0884b3a3eb8675c191b27698780d365204ee0e50fdb87d894869fbddb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ccafd960fce88fa5de4f1e018e4fa604951806368ab73a43d100df77377731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc109b1b60ba7c78dddc2c43d11546a4110fe6e4eff0d1126e51641dbee20e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7c1dc8bfea93f74790d713e704d5d402b3b31e93a09a24206f390d96a805a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77eb431ef24c70fe4f4aa3c9590d1d18e35715728eafe5d5e948662abf40cdd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907dd1985d3fc339a136bfb62068a9358bb2953c757760e44c86cbd5b180fe8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf9f1725c6d3223498438555172e135d69d026141f4841af69a44a60254fec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ccdabbbd3a125c30346f0dd8d4e96f88948603561343d01e550e257783857e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `295294e0cbc5ee216f68c7272be45596bf7d29dbcf7b3d647deeddbd7915c9bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7eade1e3e0303d4f89e095f8106e57843105e11586c65acf0df26554dccec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb362230c64ff5abbfdc9ad4b38d84910217c8f200543b425685b816b0571e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05091d8d7f00b120709f3bd8941ade3716fc91b73c6ac24c0511b90b824dac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0f761316940e5bdef3a5fa4fea8a5d455760e3077801132de0b0e8b5b528e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e15629720cbf4164552d2e80ef2b1e8dbbe35443e1459917b8160bc8a34de6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1618a110bdebcc363d77354f4a7f6c1aa416d4312eeef54c990d97f8db0627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `327e1cc2b70c1f3374fdfcefbdd9cc67a900b21a320a7a61727bc5631d5a310c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec899f71c74ae1b9bd3c017bd68b8c2405f1250d95fb68380274e69896a3859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34800a08f802a16a7e2994c26201a7ff5f6d1ff6e20c0c65edcceeb2c24ce301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1c9b6e7e067b05c3df0221952338eead9419ca713a1a02b68e05ffb90f7fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c74a3f24a018290c7da26aa16bf6877eb22f359b5350cb63fdfab3a25846686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67b6dbd70c959dfb8fff0b8f9918211d7cdc38b4382f1f3865c5b63f60d958e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b380a8c344219d60d8c27a6d2c5bbe2e656eba496a3969be54813723093068f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8280a8eab8da9ee70cc28278620fd92d166bba20740ff8a2b8d79381dc0fe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efbfb62cb25eefbe8ec06f8ae833e299b5a65b4dbfad430e10041183bd48e34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff85035438319b9af65fb56e0c59c1de1113984ffb04f5ecbf2fa6482402cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6322fd67f55db2c83822aaabfb770340503efc971aaf6bd40b987fe757c0d42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191b42cdcba7027f2fa7bd9adcb30e0eb00697079ec572aa1ddb3558c087cbef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20dfc2917ce46c3163b4ad8f275822ca3f058145b949ea365937ecdbb1992634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0223b0e3641d2ab748f8149d924aa95b1f43647932b073fa0cbf1137940047f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b462ef77646332532eb07825c986f89fbe55d80e4cd85a658fccf3e59b2192f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc9c80f00b3180412ae396a5059873e7666b97bc5dc703cc48690c7a4d3b8279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9369e4faf7f23128d5156e6d49350e126ea0917f7956dd437e7de02a58a735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f009619da1c8c90781768e8663910c26d91244fd6567762b5bff83e68565cbf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e457954b2a49d45656ed6427093bccce3bc30ea700ba1086899d47436fb01ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b77940f329d2ec91076738a0df6eaa12697abe592ad842d8265f677ce858d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3ee47ea245cc2d3cc2cb1166fec5e51b6e9be5b3438a2ab12f3e8cf503d0e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b08d8e9bc2a3f7b9f6352b500af73a15b1b3f096e7cc8217824d1d9bf4ff486c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97556e7fe6364552084c49f9b5375fa6374afdd4d21788bcea5552f8db71fd2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e014287b94b796c987afef43a545465d59029679db3c84e3dfc93ff9c3097f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c30f1babb4417216ff7202844ba1771dd22ab0836f27bd7eba4623f51f16d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be26d90a8f3f562a4a29f62d51d65a4aeba57a95c5bb21a0cfdef45fcae4dabd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9732e089c6abb58188eec0e4ec6d459a5675f45deee7891c30127f48cd7521d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abcedbf23391556f55f173207e6b653543418d40d2dde4b48d0c432fb1504741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2661c73692f8c102f42ba685ad6cad11c90ac80b8c6cb13cc5fafbc940d0fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc6e0a598af425fdf1fd244f92758c6aa126bad72f5ab29edbbc0c56ef83fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a26c9d46edb6d57c0c9ee4eeaf6af2da1cf4f8dd12d3d9047c9a74030ca3f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63418c15c66fb3da2f8987d1831a40a856e34a0553a863abcb694d229ca7c9ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd8a2a05085f7d333d981bcb84b1f135045eba0957090d480da978d4d30f4e37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4825a16e27c062b94142125c124b1c92c28d1553f07a5256ab76749c61328100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8dcfebaaa807379c6bce68b45198138c04d2100e172daaa7e6b3208a2e30f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b262c8b87c1b4649718558369bb736c680a108bcd656fd2037a01e6f8381693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b77dee543e773227cb76ac225b960181b926d78cd12ae030b23e4ff5305507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd78dbd6b256358934fae44064021f29fa51f9ce2f5c02baed0d49b7a8e3ff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb7e03d59e052108ebdbd851d5d6450d8dcd0e0fee4e45ad7f4b88d5ac6a615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfdef0f91f4b04fd99046361826d5d4f3682294583929b5479da16b6dcc2fce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec33407558871c8dcfc516da2b75f32c9ca63aa1914a8b38ec25549fed58cf96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b2b5fa992ab0091de150a483c9df2a03f34e4b80a0cdc15770cf43080c7e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3b9e7fd7cece2841d937b6b8b93b5a7c85c8f2667a5574d86652a9e4b30dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `547c828478b80ede959929ebd83baf39d7ddbcfc2d2a1565e11e109baca4a3fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ce6eeef5ed923d65f1a0b54edc335e574ebd184fe6f54957db704e1190ebc9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d6af5e0c3504b8e228343f37213d779afd12fdee16d6c4efae33eb8ff18cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c92b9be69da8c28ba20db64cccbde877dca58ecf7f241b762ffbf359321338c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47bd11663ffabdf5a7a78d73f9a73ece25e6d80043045b8478e20147ed268117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa2fc6f71edc4a6323a03ac8e726269a9bae1d8878ce626369a132f9ee6cf19`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `910cb7d544c74f80819fb4598d11010f5c7906184b3d0b9b456e404856a50c05`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `699e8c41d3adb2d6e0c36a5c8b47ea659d974f282fb3e05d31d82d1241f58322`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b36132bfc63405947a9ecfabc9b0f4223cb6e307a02368082b26d005f9724d6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7a912dacee7f79597c0bb69eea5b7aba33899d2ca68bdd8ec1ea61fdeb5144c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cda16fd62c622f56633be2a3335266428e9bfe285d20a6083d227d5f7f4a01e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7c2e007d78d5368cc101c2a0837ea1c1ae1a26c7a9f7c68552bdc71ed61c431`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f912783b45477883593e1f7032d44d71c91b0ee5088eff6fccdee82c453e162f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb27388c9ef11ab894566333ca8f3fa57f36b6b38b4c7b4dbe7adf1e92afe23e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1df86f28ce862272947b4bfc75b98062058daa6322b2204fa96517f5867fad56`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e80c034792eff3587202b1f9d947c3741bd62442a82d2b075d616761fb79c9b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4df7ddc7d598a45cd08c8493b931689e84b6ada6a4ca620952584de6e269f5e7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51c6ad6ba3d432e503aea393361462d2e9373f5cf76f90a78d5538055df9d15b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2fccb92e54ae406fc3d661a00b7da2bf1ae0a2e0f280899465b54c3d13bff80`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a5b2ca5cee1a75f3e4ba2e71442056b9f85ae66ed9cb1d119e9ef13e43250ab`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e1a037de6de1d8362fb01633078015181baab46b6e1c4c6f35a65bce101b58e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35f4b81e9b9ae332f05dbbe6a2453e2ae36505e5cfae23af770070c706350124`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e7204506cb24493ff82eb603d9309c7b935044d76aaf0a8ab6cf6a98e595364`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78bfd46329a2cf49cf2ecc68afadfeed6faf510cc727a36d795039e222599e4b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f20837a1b65cc4d261a236aa79fa3b9227e2dd7df0249b2454a87a435d45006`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e5cd89e641484ca7b7f2fcc35e5705e6c2e442c06f8a46fed9a0657102b45af`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0376f141c5b15770db0b664bbcd6c40d2f600266f0904036a249a612e293f514`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fe934f1a7fbb0e89d21ceac5d55bfeb379ba8f265dda19726c0f5e465d00d15`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3655949d54087ee31c9fddba720ed43a683dbe8ac0efacd1c3ca7ac22d3e0c36`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7ee16df9442023d11255a3f97392ef8a4f7fad446a839b760210a855dded93b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6753591f5ce4ae7448d4b10b8418d41173e80b5bac3a522a170eea6f424e25eb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1487d076e23f9c0dfc057c3bfe6db2320c7dddbdcfef47118806cc088f66a43a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08972b46511de7d665f99cc4e41741f257f8120384c0e659c754545f630e7190`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `235d49fc691e70964363a7ca479c5a8e3c826b5a29a604af03056f59af0967c1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `911da094d826d415f38f84c2ec0aa506acb213e3b8fa0486b7802d7adfda138c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f206c4d078e829dcea4777c941fd9594f119416bc0ae51846da8d556d1e279e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40f9a65cfd4d9ae4198c1529fefd351b6baeec4501f49a1472189c73d0720a0a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57dea7c1513eba75b71e3ee724eb9f4d887cd9d4ca11e5b5d3456a4b6b369f5c`.

The pinned slice decoder returns RuneError with width zero for an empty slice and bypasses the multibyte classifier for ASCII. The remaining acceptance table, length checks, continuation checks, and payload assembly match the string entry point. The Lean theorem proves that the models agree on the same bytes, including empty input. Agreement of the Lean classifier with the pinned Go tables is tested across the comparison domain. [Pinned slice source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L157-L208) · [Pinned string source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L219-L266)

The comparison calls Go's slice decoder directly, checks the independent scalar oracle and Lean output, and includes nil and non-nil empty slices. The pinned run on darwin/arm64 passes 65,809 boundary cases, including all one- and two-byte slices, and 60,000 samples using seeds 17, 2718, and 65537. Run `go run difftest/unicode/utf8/decode-rune/check.go` after building the registered Lean executable.

The separate control checks both Go entry points on eight fixtures and checks that the slice contents are preserved on those fixtures. Returning the entire slice length as the width fails four, and collapsing a correctly encoded U+FFFD to width one fails one. Run `go run coverage/packages/unicode/utf8/controls/DecodeRune/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
