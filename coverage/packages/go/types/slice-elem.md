# Independent review of `go/types.Slice.Elem`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/slice.go`. Reads the existing element field and faults on a nil receiver. A zero slice object yields the nil interface.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected always returning a nil interface in 3 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `0856feb90a0fdbd25e008578a19d3a429c4a4f25b7f99443c04b4ce9bdc29894`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `d660db434aa81b40aad9c6482e98976182f87f97660bf6f769ec74d126e89b31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f92117dffc1d0c313fb168d33da93ec74f33d3b61e9ae7a7697a3f3f1211354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4437e4766c22a974559e861591396352e0794462cab45e43f6735b132fd1ca5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9048ed8dc2f4952b53ac4b4784782da4d4e9d0fe178897480a7eff2da11af00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35833f4956837c9dd15ea2ca00a88edca998c68544f98d6ab082383fcaa5910b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f4fd7da9f04ffdf233dd15c41377982311a9dbff91fc0b0250010757c05619f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe9b8f3ac9d6beeba197e133b673344231281d20308c2998f410c05da159dc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `378704d3b038f12963edc8be5caee3b3456acf9248a31613f9738a2641b42516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcce47ac54d6d31e6ac28a29668079e2c712d295c5aca89db24ad2e8605c0c59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abfb6a68bd4b11fb8cf961601001b462b4fa5ab34623e32fabe9d6c3823776d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f128d7e93a4baf6a0c44dde94b66d785c1cb3dd27c629c4550d5d4ba4018bd52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1a9f43f870dd1444da2bf88b66aa60207f55d0f7ccce19fd2d14c3cb183e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a01d6f6299ca2e4dd0f9e76225abcd7b66a339ba9623115673a518d6cd2f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `386eb62dfb2c76a61d7aea12edac02b37410a54f63f3f5202e5ae4a0d59e5296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c85c3f2efe37e1ecae7dae2db4b747a6fc0a197266442cffb892ac6334b92c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f089c8afa55b91639263fee9d797ddbeee75ce7456443611e28fc917491cf879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c3da659d998d11178238cce9c8dab800464f36a3f4c8f6ca7fc65ea25ce170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77408d03d69beb7475ac962fbb94665d9f85618ef59050fbacacaeb4f537a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `493da98da107d45d58a8cff26adff521446ba6c58350ba463192b9a3c74207a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de7d95f0483a3af73769cd2983be1ff1249ef0a213085d16803474917513854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349145898e824eff4d66ae322afbae8c97c636164aba8d759c466ac9523e84ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68427cc8b913536701378d0adbbcbfe9b78d166269531187b2344566785240a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29e7e48b69d247effaca1d48928362e01f645d20fdf52991d1be92ecb84bbeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a77f4b2548f8428163df733c5a44113a8ee6c396d485fbab638ed7c951526d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b960b111fd0791eace3456db45e5772b10018d5608111ab7a36ffa65d0c96060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700d747ed7c83504ca617c57511c6374d23010cff86497a4095f55d3f0ea82ab`.
