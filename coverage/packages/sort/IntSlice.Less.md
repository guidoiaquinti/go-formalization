# Independent review of `sort.IntSlice.Less`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The comparison and control check native evaluation order of bounds and the type-specific ordering, including signed integers, byte strings or NaN-first floats as applicable.

Evidence SHA-256: `69ffbea4f4ca5d96f0548a1b3af55f2b4fafd6f0c2d6d4ac9a3231c492a97ffc`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IntSliceLess.lean) · [Comparison](../../../difftest/sort/intsliceless/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `098864bb44389245d25c222a92b0f758a1f782a80632b258459af0491bfe7521`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0f8f78cebbdff33546e86e22d1e393be63a12a912159dc9071f25da2d731ab5`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6386495a90c924fddc3af82a6f0c83e372c1abb426b033130ee6d07138cbc229`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dc444cb7195ed08b1e8799f5320dfa9b9041c514b54354d76e96a57152ea5b8d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6a1d6a100b6755e1ce7369a08dd62b76555d23f1ac8b9db79a60efd4b2562be3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa29e1e5adbf51c933dec57603d04f318fcdd149087b0016b5087840472c25bd`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3372842603cba5998488eb6755b7145011e88e27122a0f21ac3215b67f304bb3`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a8cf98f2fee253fbcc48a80b0503b6a382dd33482e19f452c0ea144ec1b15ec1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `05c2bb0a317c6d2dc74cbd5a37528aae73d17aa892318f09772610bf6bae786e`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `bbc157b9ec3617dcc5a497d3c799966f810bf760714213ff361c47e09dbc3d44`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a6a549d7ecdefd530fab476387b1b37169497bb1ac30f3e4aadd50f07ac6358d`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `93472f885155b5410c7de62679d5d9c69c70b5e3ca2cd9d38dfec21df3ab6211`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `673c4ea61ef91722de7f745be9fc449a7a024cfdc36a293de0bf39d5ea16f721`.

The first invalid index faults before the second index is evaluated. The control forced both indices invalid and rejected reversing the evaluation order. The signed comparison is strict, and accepting equality failed a fixture.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ec047405c62697f5e9e0f7809323c1773705f0b3561a72a1d5d5a182528ae82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7154e4869ece0c3eadae7eb72a6d01dcbbb06a498746bdb1a1604c5eb8eb203f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9401338022268fe3a1dacf64c1d3514be472e7bbad2b01971e3ece40a3cc60aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b447400dfcb60727214c841d510901db60147875bb77b7c67bf27a059ead4c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `667e8d4b8e76a070efc2bdda8fbe05296ab421299a06e1a0ba88774b0c2d1a15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff4bed67f21816110ee6ce21043b313a7d85641acdecd1a0c5b3b183a4ea0fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15580675250a4b44ed733cd757e0779575c9a918d4b300b1e4c0a0095ebe8492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f63ed74112b7fe3f5bda992211ae33ef15348e489ce68de80e9aaf30c2e94d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823b25e1d0a847207e325eba3db284006e1435e417d12b7e1e0c09f33881c2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7e5bd813f24815366a921fb43f8000948512b31d4a13d1c57f3326a7dbe830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a019d00e2d65cf2855e76802698e7438e1aeb28d82ce6c5f1c6db0b4d5b3cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `651c8c2b67b08aaad041bca5ddc095d089b7620c1e92d46f77a6c8def4bf0232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1764b27b9d279b7c2fdb5787064057435dcaaf088d3abdbc1d2e35a9f66da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87e15c77f9af81603bfdd70109fdbaaa9b3d9525ca09bcc9f7d64214a3d871a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc55a89be3928d9cdefdebe3a1da845c0e43a8b42d610fce7cdcca1daa3593f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb41a24cb8808f5cc093036de4eb2ba669aa61b1d0bfde749a7b68cf8735a28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8de991ee6076ad6789d2e89597f0650e44f17afab57d70243428a1da9f9b61c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80c9f06d8bb82b5eac1258e74e12e3dae4c3fe07cf856fc719914136d731440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5b1ea8a60f53b895dbe76f1d589eecda97764c8636c28310be681e66f5758e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217dff0f37d9102155a289bf074e2b78086109d9988e9f0fe5d8defdd4520074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47f2140027ee57d34c2191975a81da31a677eeaacc8fa68ca4176b47dcb50cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068b3402b3c15024668e23f8e931dd628fda40932fbab822ce2ce4752cbee1e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7353ba3140f5e1c907eb5a20c0379892f5dcf325954566efef06e72d98245505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7101d64964255d1c2f6cbf905220d73213ab2f78e209db5e115ca34198ef975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89383883546a7677d0f5991c89afe6f61d5a41b8d12cada5a375c2129d354dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd90d8f448e1fb94a2f2bd827693ae7d2c26ca41e0cccec794d161813116d695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f49c7e5ef94ca38ece6aefb1611f2bd3ae6e64fbe3636a4756b0d74118a7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968ebd6926117106e6976d95a62a70ecb464026357241a128e9fbf07f8dc0b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c72421216d7133df742af06bf68a1bcea44f730a9913b5837cced09db9c717f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c45e2bccc18721e58a86927ced6d0131081a701c37a80fcef806ee7ffa388c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e1b94babf9159e33c7aec2af507ff0717ebe6b9e9643ed75ca6425237dfbd74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68cef40a8dd66be83d14e334aa260457ea6f0539297523652263ae772b5d1025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a4ed11ec03568409cd1b66f0c81b72072f3c62591fbf8894192a675c9e35a18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5f6aea1cee8ea07e459d1002e44b462ff323549b6490cd66b5a506d9d31cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bfedfa40ac9049b7d85ccb2f0d6c25c60b55fbd2f4a452a9ca85e786c6b727d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f041d0c83ec51e42dbacc8c0ab32d88083bc09ffbfbc3336a9f07d988fac78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ac49e335151e2f421a54b21a13043a5f717e176b11276ea8121764d0026514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5102846098efea6b70c45f38367593b9048eedf978ce3db1a530f183b1ce4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c8e1932c5789411861ed2cdd06f1ec21751597da4befef5c051f8d416aa163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121d6bf9278cb6b75b26087da12d425c0504bb4a02460c593b5b24a79504a814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc9e9ad0aa081e6a1d4c07522ad8b23282257f35ef1d5bf2f2b5514886edb654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5119bd3ad5d3d13667773d91ccc3c9b690abd448228f894ed8cba4f030fefb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433d600a637a45406f8a4d45c442278d0a7a3a43fb0f945059a66514d2d5812b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d395607f09487f5189eb5f9d8707a40de29adaedd5bd9fa55ac56e6a82852a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6837a144268e59047a0bf97a4500131b5f5f5d3932df26ef2bdd88b828dc429a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6168126ffb64777ad0450f9b8a0b236c586c62ec867fea99a7afaa99049232b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60eaae8bf27fb6eeff6bf871a5b55a13d80a306e2521f6045888551703f1db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ec44faeb31a4a961e67589fe8b47b90e4b887d59f781e7b1c6b00bda9cc5048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `698bf00ef4210b22ba69a2d0ee1135daa514a1eec4e7db7ec7f5a9d370a49b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7a01727d758664b77737a95a6f1358d2002245a79d660ee48483bd87a6ff4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd74b364dd4bea28f193968553dc07c64ff3e52e9cc98e20a15aea1f5098f141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39952d0999a32ba79b5a58b41bd665ff8e6fbb5a66402fd1015b31f57e06ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69f275f7257cf2e832e35b196a19ef963b46a30451e1597c9d41daf5be64aa05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154279d074fbb6c2a2e9cbbf6cb0483bac8181a631e0f517c98ed5b057236350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f388ed3279917b9df2e58a4d3ed9a7dbff35ed6cf9e03d164b17dcd91c7765a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d99d480748ee5f9820851a6d621e99bbc479c38026b12479d8b550a6b249bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2662897c83ddfd44b8af25e5715d610fcd30a1e4a1ea948348d2713e5e2a8bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d20e74eeafdc804fa83313b5266a9f3b802216eb1ba51be08470443fb18b1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92ee8b0035cacda5ba484699eb9ef8205e7703a5aff1a0fe22e72494d9c7ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d36599da848369f1e442a8db6041db2b79e1ab6239a38746a07c9b94ff27459a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f937bb8df63ae279117b03b6af46af1e28ba228f2324827d522da95300644e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5feb4e88da684d9564bbfb1d61d2ea2f03774f8fb27ab1f8eaa53324cbe5cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f49dafdde6b82754912ac98d474ffc991aea37d8a36520bfee2a7e85922753b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953672e34c153ee130bbdf9372de90f72d481155698f1b686ce382031deb0fa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93347a25770b4cdbcd01c72fd8bb3a366ce9931581b825147b83a438d26e6256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `306c430abdb7958d96178d39435caf082a3147c497f97b451010108ef93a5d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc1bee86db18ea5ff9aff6ecfdb5e7a4d50b08df7871aeace641b851aedc4ac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c005e140ee91f548a66b7ce227b330db05aaa4ef3547e79f022d85957b2d78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e17d85fea4b3a5ef65f3135f7a33947f9364a82c513ef9f47f7ba4f159549c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8216146f847d4ce889659138e11e2c66c18bb72b5ff5ca12f6b9d7330701cd4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad03754b013d0bda99e66b91b253eb2337b3a8c96cdd014d9cc92236e3213eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bf5be3837484c052b561f43a8207673db11d184ea7584130d795db1b10e770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c40ab844286daabad4d89714107a45d15624e880ade37af7e8fa2bc7ebd762e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1504f226f72b2f0b4042843c8049fddd37c50e2d82932014fd5378c57e0a324f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efbb89507863b891a09501041c3a1e989be08d0269b5c815fdd9c64be8a9252a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd9ad3668a5b619bc490984caa4876b9d4fb9b3de434d1cf780d5b40b8a3f8a4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75e634c5c5a710513ff410acd6a466e56f3e7a78b18ec1cb1e571455a0590873`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bc6c19d13acb7d70850a79beaaec6cf552f2166e57a5f3e5c9792e17d85c480`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a027bc799abdd631a22b95f077046f149aa74cbd17b772e14452803d06c8e5d8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88a6d0cd0d67cc5d6b3671c8d6b138b8eb6a25f1d9b423239928665f14e7f28d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb2b0541771e1f0bb7525b72d6793e0748b5e4834ff5a386b709f2b27125d1ed`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7acd4b2adbe4c90e8c888dcb461cd43f51fc026f8fa137c6270c7b3f98b47481`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f3a3570f45bdcff5adb2a6e8afbfcd4c6d56ede9acf6da04d579a98c4cc7415`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68dda6642dbb1e4f5a4b7d2a6aef984b00765efae24675ea331fbf4f6d69d878`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9df9840809a28153605b8d7475ce6e537919e6df1181d73a44ca4fc6cbfedec1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d4426adad362bcb997da7dda2be66b787b31523c68c2216032d23ff68efc286`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac7716671cfb417d972151538727855c532c367186afc6a49f1cf41826faea47`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6b3a5c8081c4b0b8980b05c48407b294087f845d367cce992a23df6318b2ab4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0287ee45b5ab281a029d5a1b880986b3b686d9c9ed628ea245498047525c96ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ee99c0e82a70dabe9868cff37a86fcca4935086008b99a50f39a40bb1dc26f4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b158f7409fae70eee195a0f586b01a0e85d6e00b067556f925a6f9263aacd3a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6f77541009cf9dc31bb25ff57d06d925c7caf65ae18b9438db1b387511acc5c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c6677847eb5aa18998606ac9da326dabefeb012f952383ca51e78651585301e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31cd758aeb46464f0911777486f9559eb0fcb7d62675a9f1ec2abf374e9e090a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99a0a9c8fac6c9615b6a30d8fba39456f880beca7eba2fd9988dc26aee40b7d3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4894986996183f0912642044db3fbee5c71ed5d92f09b854b917d7c39a064ed5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f367fb130f64c33111dadc5d42c3b031db4992802488a8f4f8a3048a681d1fa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68c815e3886f75176118ca280ad7e953abf3d7e8cd7bfdfd3a653f553041742e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c10e6db40b7b747393bb50ff85c0fdd407a9bcffeadfc4d73c7392dea1470d9a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c8688eb3a955bd7b43100a687e571b02ab48c4b6d69cd8d286ad53a74f10fdd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7430f75ea2582f53ff29540caacad2af3ce3e873813e3c442c7afafc14e525bc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36a3b501cdb18f5b4fd8a8b604281366c2690e7c616c8dbbf8830269f6452e6d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17aa547d0fcc3bbd83483635a7a1acee144a34fd77cbc2513347e33606edbc70`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `584f5fcd43791cb234a711d1802b368939de102dd36993eb675102c06632c078`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `697e0f24653838335c70196ab052439e34cdc2938dd29ca4593e21c364af7f62`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c95f539eed93cb8443ed1928b6e51a972b73a46263ec79bcc0b68d0b52bb624c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `273592a911d2caee3ce9a6df04f3ecb8e5a7b6f40f2d97fa706b1a6ff83cdbe3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84841abeb1ccbfdad5d8ce2558fe7345e3e1734791ef86fe9d41eee2809fdd5d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d7590a6a0c8ff31b5f391417f27980d56358a702cf6cb6759a20e622ae52051`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41920c93e32ade606f7c5e92c28afa3eca23a5109aaf4b9901d26ff34f6e1f6c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e184cb5cbb4b9ff5ea6d230c2a223eaedae319602bf7c9009469c7d708d203b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e4b082af2b37d7df16f4908ebd3122bccc6db7a9e9e9b337556e4c15366fd79`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a619284f8898089a02240f6e3b08a11775531e84a6527236722f94d661b08a1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3447414e3ef988ccb99bd83266fb1df45ef6c6b68c200bb4c4b5ca1008489c5d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce050711101e17c7fc01b450b22de64bb2ba56e3261da01f5caca34629e7c885`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cc1202a5416dff3b2785f48fa96c9bc27134be6c9673d30b58af1c69da54082`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97818d51551d0fdc6b6e5815cb51a257b054a47abf8c0c13732d0366c2580a07`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ab630aa247c24c4f0e9583726d50232ebb45e2838d0159dfd35cc56650d096c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbc597377c2c20dda2f0ab34ec2725889692607c1586d4942e6e342edd57e4a8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0156d6d7ffc7d3e343e78b64fa48e1d4e67beb6bc86f7f1d12adaf411b80e820`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `870e44f19f79566feea7c37f629d5d7d31113e674e374191571223f3cc2e4073`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7494ef69673ceb807691d345ebacc55f9f45db779c2e46d443f55df3e9e203f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34331adb879fa299f6f199ea1080af249ee850de0cc466731e73ed6379ef6f42`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82d2d537c8a16a9821018f85b1f250172eb312c4db01413652e64b7f862d1de9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efe13b76a6bcde4790eb2290139972059c06813e89e400830bdf57af8e024be4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52fe7615f6bf7b6edcd5213ca6039324e83925c83288242806313306ed8f3225`.

Go loads the left indexed element before the right and compares them using strict signed integer order. The Lean theorem gives the first invalid index or the comparison result. The Go driver checks signed extrema and equal values, and recovers runtime bounds panics to compare the failing index and diagnostic text. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L122-L126) · [Lean model](../../../lean/GoLean/Sort/IntSliceLess.lean) · [Differential comparison](../../../difftest/sort/intsliceless/check.go)

Go 1.27.0 and Lean agreed on nine boundary cases and 60,000 samples on darwin/arm64, with 20,000 samples each from seeds 17, 2718 and 65537. Go passed five independent review fixtures. Comparing with less-than-or-equal failed the equal pair. Checking the second index first failed the case with indices -1 and 2 on a one-element slice. Go reports -1 first. [Reviewer control](controls/IntSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/IntSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IntSliceLess.lean) · [Comparison](../../../difftest/sort/intsliceless/check.go) · [Control](../../../coverage/packages/sort/controls/IntSlice/main.go)

Previous evidence SHA-256 `a85911450d12968bf88fbaca80327b780307dd7479a2a4ea03bce40f7e551517`.

Previous evidence digest `184f23e6911971afe14117b6b85434035db2aed9ae7e387c01cd2e4079e53c49`.
