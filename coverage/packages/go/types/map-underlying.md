# Independent review of `go/types.Map.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/map.go`. Returns the original map pointer wrapped as Type, including a typed nil for a nil receiver.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected returning an untyped nil in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `bd996959f30ae858a7db103bf8bb8cc439163c14decac90817ae35facd5b5eb7`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `89ef8228771f2de30498329b1a719ce70f147aff7b1ec1f293f88d8b95f9d9e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5d206fdc3d5ad561dd4ee235d556c72bf1e3f1b2cf5c794b7afa86a6d060fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3454dc5ca427bd6fa1d9d710deeab166b2aabfaa1898273dcee7a6718886b763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48bec92f7ce861177ff2653e668bd3a7c4523f0c964e45dbdd8d6f39f496e63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4512bf2e9d335ab2e409daccc32128a8504940b2213b4b63f770b4a1eea1f19a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94031a8635d5b9f9d94838dda83343a05c85b15f2c29227bd48b1e41c3c0651c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e91c165fb618fbe65bdcc68b6f3f101457e2fd30195b05d5f19eb739f49f378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c71dd61bcc1fef157f4969854d6403195b59c28102eb45f4a43be1b0448c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbdd5302095508dceb24fc75231c2b4d76af6153f705fd7fc57298d23fd20ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eda2de5b80bc0d51f71973b857dd22b7676fed32c98f329cf04064be37bd580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d03ac7ec0a6bcc6a44fabd8dff1c997dfe6e5ab07a6a5d1e81ac281c34a4803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee40cba75b2bfc75e4d21393826da3a37d688eeddec3b0d9c3808fdae85109af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cef43eecfc5b15403055f07adf05efb06cbf99b7d945979a757d4388f09e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a227b5854dd38283d81a40223b94573cae60304a685828c4f4474bac0909fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea47bccd1f56dcf80b57ed1077f5063a6d3f736f0b9bd1eb42566ea93019a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc86fc83cf8b92419937ca6f5518c2af57666c6035674e2251b1807f27fc7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f97c6c7ec7c3ffb042c7e6ce316c4c5078df47e6de3053d23b5876ca782c10fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75fd3dd31adca4e2aea54007becb16f52638cd07c4a8adc2381b5d5ea018459e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c12ac977b807736078aa5975bec53eaaa1c544df24465f23eb89aea66d3fa9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1854cf617d1a7e3b54500dfad8bc6fea1f72fd9a9a2e1f540dc5829f4b929cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126b5b1f4377fd15948273cd50078f789b799eaa4b162acb46b3784c936750e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e374157dc0ee5d308bb4414127717f0ed112bea677e59512c308711d2fba9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74822fd50c1b96b0e6758edf7d44bf14e011b9382af51f58a242f0b9b110d4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99201f6a087745b46c54771ef53125b92577b8a3912b0ceb5598946c5f4f7f7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d3eab9a69d067cfc06133d77481a31db230d3a7b5eb065a5fc33c65e9e2231d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0e12abb83d7592e2ad11fc77a62c2a0c8a8cbf3926e1914f0f0b46b0ce10e09`.
