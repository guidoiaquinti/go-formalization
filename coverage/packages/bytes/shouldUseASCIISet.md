# Independent review of `bytes.shouldUseASCIISet`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ShouldUseASCIISet.lean) · [Comparison](../../../difftest/bytes/should-use-ascii-set/check.go)

Evidence SHA-256: `3e7564d47ec439144cffed7aa17f316f1b80d28f470d240bbbd4fbdcf9db2057`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c85c2bb746063b76505bf614f22fbb882785aae2c4f684ffa31fe3c9dd0bb133`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1331cee99d2c4a0c00f74a0fa889ba11911446a44d160e5af408b7e9c5b21028`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aaf52fc13e60795c996d9db5606d5821ab592115aa628aa6ff75dcae8ac3ff5d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `559f77c2aa6c37b0be3fd2da83d10d8da7f68d53592509fa7957071c6b49708c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3fcfb8bbe25aec3f70f9306da657e798f784c8ab7a95c759a8416e89dc26949`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f76c194dbb4e32631292fc93b65bebf65087e50ec0c402c8d12b35e36974c15f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `466989f3fe8b5be8254ff8293abf12dd4e1924dfba075cf3e6ced2ca73d7a5ab`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4a508ec4e1d67a3d7dff1298447c6e82fe45536eef4563d48073aaac42e3deeb`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `78db72342ea49ca8709f8ae1eabbd8ca74a1e416d1c7fbfdd0186b9c6e40d5dc`.

I independently replayed 545 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The isolated model and check match the integrated files, and the registered control passed its distinguishing fixtures. Previous digest `b4b9563abd6a668cc0726f530cce07412fd97cb00bb7d2cf6800d828b9fd3082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b8c2463955d230ef0f151d1c3a4c4c3ae9379ed788721aab634cecce3b9fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a32875d26977ca4af3c57c4ee9bfe7046bffa1aa1aa31f971c4b3595e57afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a7a4337e27baf66f3eda02c14e3b4b216fca6f0ccef2eadc5fd28f290cd368a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08b264eeb2885e17f24b72f9a1728ba1ed1f2272675cb1b5546dd10d45e3c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f6f3686cc2bf4665e1e2507c90c09edbc0e88875b495d73f54f9785872a50d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3676d825be920359b4123a316d07a2498eee2ac783685e173410a42ce529c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb3331b5490e252e3284a2d35d3e298c0821107421c1bf4964fe42ce7870503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de246c4181ee02f05a8a0509572c9ce1c2688ad36bc46d0342379fb5fc75aa10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60b6ac68265ebdf540a05306d38657629ea116829a4c125db04a6dbdfa32b89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0c77f5ae069cbe62a73a1eb0ad7fd1bf85988e1bec10de54c1fa56f21719c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b7d55a682cd7d1b55f02c8bc35a9b4ef600197070338f3572b0eb6a64ff363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc637866dfb5d8794086ef955f4a70b2891056859430a6972d19e35deb516ae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448c22f4dec2b29682a887cfbaaf9b0b6d94c8392c17aba4c3d42ba2dd1ab95e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e077d336039a0905615895424a816e7a32a074f4e889289116d4f6ba534c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71491b70cf1dcd3c9ee7abc729e1a9d3350e8e35a436a6e4fbe776f994fa277e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298afef2218282b13363122bf25c8c86c2deb724e9cfd5e56d2478c6a51a3b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15567db7c827ffabe69e5a5a5fdc30596f0dea2fc2852fffebc2631cb2f7df51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b1ea052a42537c5e25be1fcf32ed8c17e34d960664e8a6ebec69582d3448a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaecc01be9b444b823cc6947074ab1c8d0f9d71aa12fdd3c18fdcf03afa3f2a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17f465f3e6fc128a7845f8b820c4e49395821f1ef114551a48d91f7338e47d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb6cf9a0731c3a95a33c7bed8b8978da90169ec7fad1521b89c494e98edeb5d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4dfc736e7c6b7b6176a6e38135e564b4b6b0886fdbcb96a4ca98b9ad5a8b31d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a5d5ecdcd92c15356b0fb5e7e605907a79df10510377772144309f4e6415c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8669f1ff07f6e35c9df9fe612a96cbe5237888b0c2c9461df3f5d663e7eb35a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c47d3ef0982e696b8893ed4e77e180235f79c6981d6376c2f49cd7799a28f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d47ffd8e9c0ab8fe968a1d643b94feec75a2b6ed3a279c74875b8ce34345c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7c0fc23b426bba0061a5c6727532c92235df99ae3b1e806394bc4d225b8aff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d46852b0c2ecc9e0ef7267a087d4d8eb79fc21f1bf7f01e4dcf3229573f2a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f269cf24e558e6023fe0866495825f0764f6850df658fe1a6ad82099a3704fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f96faa1e887f9e626d0a9bfe8534b337e0d3fa33627c0159371b57726f289b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0012d7c121b9175e88f59fdc1d6de742d3efb0168a375f34add50ab12cd328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a533ef200d9f0f7940f583b96a9d2ec79698f75e5d12819752468ddb1ab160f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1695be4474969e81b37f7efaeaf78902cce6e99966db10615b83857f861aa448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2debcfc2a82f1a27d677601002274b09ca6cf528639ca1d270dbd70b8b1b6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb9cb15e92863d36d6b70d0c8b314ce8cbef4d6c51dee2c3eb8e792aaeaed39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edcc4ab0a4b265258a0b2d32a1bfd1e8eb35e77e376e88c8c2a90fba0151819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b345a7b120ae611f05712c22a8888abffc28fc229576c34dd5125a34d86d9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff5abe6a2b65d7a0c065d16e2df3ddda86595ac126381c21a5e17979bc302d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2895e617495c24391916ea1ffb02e58ed24023f48473c8e5cd75b31ddc8c277a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c1d9a8ef0321c274587ab1c72c1e351d8b4650f90ed0602ddf27ffcd3d95a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68d43615e8c29c284bbe1b81f2904e91fa7b80d7dede10e51aad09c2f52fe02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068bf711ae4e8a553ced88808a88eb1e5897784339db3be879bc4968abfe4588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c0688348e10062503e5a8794986d3e8f820ae5409ba1b64e8cce9109a2858d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1171a120f38b732d7a2166b6e4f554d6e407ba18fa154fd98e186a4519a51595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3719b16189ba398d01b4f7c168ab72b63796696526e164cb51262ec508ca88b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885d3a50e5ad3072a79a6fec5f68bbed6028a997e7270a943fe7a194a003023a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c02d4c156cd37a1ac31988415c56428ac9fd6ade3bb43e4487167427d2fcbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6a6ecc0d2406e72b2d7760d1cb0fac7fe43c9710b9e6ac855b199d5536db73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cde9e75e0dc0cadb948638565d075252842f119e835e059bd1d684695b4325f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af9122cdeedbf32228268ed712d1b82b9b63b5c74b1c5c58a3ac8fc5f61b4d24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1aa1ade63780cee84c1e93ffcef2654d1cdbb1f94ac8c1265f126be06143e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5bc77b34ab1cff2fd4c77b1a327ea2d87c1d6cbb21e34a003089f28ad9111d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93c16505a00f00d6b74a15e7f2eaf5dee9e7171d27c2238f67523a5dacc35890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30cf015cc358058d60258108f974a10b6e67a81fa2aa95be0f09ab13fda50cfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a4b69f4d81f65b5dd2cfb88c3671d688e1aa45613a6e2acb7de447bed1c1380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29ba293cfaf2bae8c9335262e278460c4cc2d70f6b889c1924b9accaab95a2b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f2eca164c269870b6bde9812b1aff0bf5e9b41abd1d349c1a60d2ce16933b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa026134d06232949091ed6c804ed00d4481d1b88ad9bc42b3673526f0cb60f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8dca07220f13e7d4a0e14b9f610d0f4481272e84ae9d01d00d531d7e0ee2c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76488d16f44de4672821a9c1a70f494d450b0f807896f5f8d33a62d766996168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a98a2aefb1d04b29a0264da4b2529bab8d418633a1177c506e3865d637bf4af6`.

I checked the Go 1.27.0 private helper through the same-package bridge. It compares the signed native `int` to eight and returns true exactly at nine or above. The Lean theorem covers the equivalent comparison on all integers. The conversion between a Go signed value and the mathematical integer preserves order for either native width. Performance of the heuristic remains outside scope.

The pinned differential comparison includes 545 boundary cases and 60,000 sampled native integers using seeds 17, 2718 and 65537. It checks the threshold neighborhood, signed 32-bit extrema and native extrema. Its direct native and Lean observations agree with the independent at-least-nine predicate.

Fifteen independent fixtures passed through the private Go helper and Lean. Changing the predicate to include eight fails one fixture. Changing it to exclude nine fails one. Comparing as unsigned fails all six negative inputs in the control, including the native minimum.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/bytes/should-use-ascii-set/review`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
