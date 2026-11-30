# Independent review of `math/big.Float.IsInf`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The fixtures distinguish negative infinity from negative finite values and negative zero. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `cd0305d3897e09a994b38599eedb35a47e1a6c5d684bdfc24e79395d38de6204`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e52bbe2081be805d963648620972c407e482c88a4496f3dd5eaf2acdf6192aa2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbdb3173170443541b641fcdc527be96f040562c5472ee3f57d81acf953767a9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8b4fdde7699e4551108d33f6a6ea116191770d83e2d5427f85c66c7e8e082d3`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `8ad0e96303a9c8c90ea57dc423e4edd2fb4c825cf8e2b7701887c9cd6986ff45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5932fc1e3d92716288c48521777ba5c11dc87974055bc4c766ed40940125a9dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d7291fb6865996854dc695a83f0996cef0efe1d10404e43281c41899acf111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `470eb33da347992fc38b567cd897634a11d480de751caff5481e0f006c08145e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b09ff0a671c2af5dfdd4cfb51f37e0702cc3210beeec7d483bd1374893bf435e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad2041dbb2672dd4c3234cb947f4564f899de1dbc8ae30316c55ba7d55ad5717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d43771f3975741dac3629e32c122c3356fcafa2182000367d3d832fe3266a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768bb1e91d552d07fb3c60636e44ca70ff6c9fe9ac4f930ecf2b902f91963a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850133d75aa06c278379be567f55b10c6f6172e2fe13be81ced9750c881ab3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2deb4fd3476d2cada781ebdc887f7f9f0aee5a2a55f0c47fa8550fd3a781ef5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3bd00103a3497f551cbe93c713f1123e25578e1cbfacf9fc2ce3bca1e57d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8440dfc3a651ae9577e515a3c6650bfacbcbff950c8832625afcb5eb8f020126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a2b82b5806a15f71edb5ec4afc06f2117bfef9558915fb7ba11a55dae75bfab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74879f90838c49ccf5804c619f6bc5094292c578865c09e2296f984fc055859a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e5a609ddbcbd5eb1a6967c7ebd42f665357bf87bd19fc57f90499bb627d2915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8625180f027053a4dace28fcf47016e0efb5fff33d6d4a89b7213f7d3d9cdda1`.
