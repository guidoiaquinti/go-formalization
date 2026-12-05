# Independent review of `math.erfc`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Erfc.lean) · [Comparison](../../../difftest/math/erfc/check.go)

Evidence SHA-256: `ab54cc2fd9d44cbf87ab853c8d8a60b04b500ab6050a644fb0bf6810f06ff0cb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `502fa2a02453814a4bf709e3168574b7c9bf2b495d9768e7c37c0d6283dce224`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `60cfdae73c6948a168d1a37715ba7e6ebffbb93d4576de639c256a0da619d66f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aecc7c0255d0d7720d82aacf6bd6377de05c233a4e86a454396e84d3c5525a43`.

I independently replayed 102 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The limits and independently measured reference differences in the existing review still apply. Previous digest `820c07350efa0da31bd81801cd259d0685636ec3f71fc23fd234387bad7d1d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b37ec98ddb9dc5e1d85c3f4e9bc9d30404dcdaafa1dfbb1868e848a1ad447c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdc9723d9151caa158ec80e66d11c5b49c90a10bdb138b37f8f5f3c368f2687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b274d0ab50ecf116780c11d996a62854224d802483b37ec05eee3f0c6b81203d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b08675bcadbe4dea8d79a1c373ad38504e2a7b4bebd0f356d90bd7d775dff311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27fcb3d4c6358d068bc689d57f407b6c40c2d33a0d0d5cbe3c7cd74dcbec8abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ee144245927102146ec2292bc3eb98614164f92247eaaf829172a7d0d1bc2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65d52c5c5690e3b67a91c5c029462262a808b0d460c450ae4bd59b54ab7470e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292b00fd023c87bf6c419c6fb372ce91c2b056a8c0b23c5689fa2b3f6c44d294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a664b0b0f5ebeef2289296ae1a019505af380cf84f752fcb1bab83b124e84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db8c2d9dbe5af434e7a8e08ab0626d8436fb7627ac2d58043a3f8c2db41ab675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc06a697499cbf9a22c2b90cebb8ae94c84ba13bf847fd8c2c37d7e321b1ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c744d2bddf8f0738048309a3ee0de803d7507695c9c654e03d34a846e936a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc07bd9d182d868f38c670456cabfd04cf4b882e3e13024b3ce4c96eed197007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a05bf5474cd175d5bf8701e69592dc666ecff77835902e322a08ecf132709a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6229e4254436cb654be1776c74480863cb3b140387ec9d31f672ea305b2cfaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de096d3dd0801135f583218c753947f02cb9678367ce4327511765a72d5be243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699d82db65fc1150c008fd920508d5031ec8b661cc7bbc28bfbe7b058f389740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `015615b782a7b1b07ee6fbb93484412ab511e7d4292cca20584244c8becc5111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34a3d07de3288b833da897189e21d1e5c68903b61f49ea9880bbf5177235af4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7b01f228b6e85c17ab23b3e83fe5c56a858d58e5b49659fbc5b327d405e3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed5f7131f711e307900e7d885b4e9064961a39c0d596af189f95e654e5cd92ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ae0c7e1c59ad7986cf5ebf5aaf6d6c3cd2d1d9ca31bc87e8896495de8d8562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4680e2c51b567da8844624d892314de865a901c9ab8d7de3e727674091b427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b633c50515953ed18987511e687e052843bf7c33b82bd6fcc0fc54ee3601d201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a970d941ec85c50422bafea8997c4076044a93836e59ee16f4a940fcea5e0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4acdfcf9e7ac86bbda14dfc92252b4508695830c7c2b88fb44915415ac75aff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ffa34dac3ef533787cc1a1b8b8c9bb4011b342568e5028ff1d9e82b14d07e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0347a0012ee4e36c538801fd2ff16726b439b1b8ae9215fc647d3e3bd16bd6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0281340ef53a11300e24b3283da832be3afb6326ab4287c71ab07bcfd61522`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819015b3a5f5f95b95eaa6a728e42632f3de9ffdee311f0faca971e27021d9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b46d04f1bfb96c47c8296b052ae4f0cc78e8ba85d3a7d8d04a86e85c38b6fd02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292ac63cc27fc9c60d20458fdd53aa446de3883ccc96d2a136c077ad087479c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19e67396498b9e0cc5d603f4699b721e06a2d181247093bec96b3a53b35c508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1cec5b6b153a87625fad4e44a04fee2fd73a7a0a235d6a0a56c57d1c422ab30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964c349a2d91260ed3386d4c8ae97d38f746b9985d393c2204c9063b0e57bff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b884b34a6bcf027e1b83f0fac34d593b87a32330864df1a62705abbeb2e77e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ae518ff978dfc17425ccf00acd60d2f8d8b1aca2ef4a71efc450de5c4e37e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ef47634ec8ab841e95d18bdbcc645e6be0141408f26753a40a4ade2db1d9e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4d2471be590cc747d09b8d669ffbeacaa3fbb196a890772fbc7bd1f071bfd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c80abadfb8302464ec3d2fc5a4ffe8eed90a28c4a9f67ec842da458a03a796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4085b45fb188451a83737e5299644acd4cf067b5a60b841bf22b2c4ccb989196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc2b1e6aa8bcc8efd66adecf1f515a2ab7365657cdb06f7c4b20486031b7e847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10f79b22787d839a7781c535a6ccd090b4776d094b723f27b56da1ea3f92b4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad1661faab4ef55c95c4e10d10ec4d3bd5e5e1af762209b0304472c46138ba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff6fd02907b3e136d781525ecef052b2ed7d2a218d7e01609d4dca3675c68ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a84acd36efe2bc9dfcd93232a9142ed52fde2fea7a6709034b9cf1bb17c6e4fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff49baf19cd38191765df69764e1749eb0e056c50f98238612a65dcdfc80352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a36e984b6c3c15019bd84577f2e60d20bb3c047d4b075f1078c04fd1a74508e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1266166eddde7163804f1d799298a786dad25fe93b42ae067f9a7ad3971403ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12cf4c67992c06f109760e0c6cae8c39e73cee14cec635dafdc183767365e8f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d908551891e20d6daa75c8219b0fc825c49bb78584495b31fffc4fed4adc0eea`.

I checked the pinned private helper against the Lean model. It applies the 0.25 correction before the final subtraction, uses the separate rational approximation around one, and preserves both exponential stages and division in the tail. Both signed zeros return one. The model covers negative saturation, positive underflow, and NaN classification.

The direct darwin/arm64 same-package comparison replayed 102 boundaries and 60,000 sampled words from seeds 17, 2718 and 65537. The registered numerical reference differed by at most four binary64 encoding steps.

The independent replay checked 44 exact native observations and 220 Lean profile rows against reference encodings computed with 384-bit arithmetic. At 27.2 and 27.225 the results are exactly two and one subnormal units. At 27.227 the result is positive zero. Ignoring the sign failed 18 fixtures, forcing a positive zero from 26.5 failed five, and computing the complement from rounded Erf failed nine. Native amd64 and s390x remain execution gaps.

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/math/erfc/review-generic
```

[Model](../../../lean/GoLean/Math/Erfc.lean) · [Comparison](../../../difftest/math/erfc/check.go) · [Independent control](../../../difftest/math/erfc/review-generic/main.go)
