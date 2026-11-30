# Independent review of `go/types.TypeParamList.At`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The control selects index one from an ordered list of distinct neighboring identities.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `07f59f09b62e16b785e86e0f49175838da3d92a7ac0020c83b59766d65f9af8d`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `07a6a89350338aa767cfc494de34aadc2810b643c0e023324c9accc013625974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e20f6a9c75f7907231c22dd4adfb16885402a5fbe0984bba1eb53b0d8c08a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31b426d1b0ecebb6f6aef4e8db6a2e3ac1d7265a6557f2b97f9e92e8e63aa68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091e48dc1cd6f2c3708c66842bd10ae8c5f4e0111ffc6749dfd357c86e41603e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `970833a603e9aa114866061d3442b26b499deaae3d3f603999e4eda9528f1d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbd1bd03dd813919c05c8b4a3cff531b0473dcb3dd81c7fb826568033b15191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12d18cbdaad577f1c1e38f619da48ec15321d6b367f9407882edf16c33430f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092df4bf1e092e07bc88e1d0c544663bc85bedb389d1d97f4aafbc11b178a3b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f0d889eccf2ad70d58fd62debad4c0ade0c090055259c497dd88c6d5cb72e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e0ae122c8a147ee32113520c190801abb3227bdb4ded14a89701e2c689b35b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39f653eb6c13d5729e49f4407eca43017eafa19ab0d8c1c7716d7b22dcb51dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b90737632cb6981ba7e614c786e53f441731facf878253c64f7877b411b60a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23080fd30c9ccf3b5aa82c268e8a403a619a4c3f4706410ed39f73cfbf2f04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ad3a2f68a00921fdc98ae367a7d9e37ed018ee9f37aab9f28abe506d7fbc980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9b18fa43abae230826ba6058d48c73375550bde835e43ec2f85be6b561f1df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5b7ff07661ef7253abbfe6b8f5aacaa540cac096d2a478d5a1ac188afd2f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `958e743645d0454e4aeaa4afeec8bad7ee43aed675034f94558c1d437446cf04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1204637787ae391f89e676e303c570412a44d1e36a4bd2813589f15c733419d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ef6869545b0074b7d86182c6b1c72b570078171182c2b0638d4d136a771376`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d6c5dacbe027bb2750d51b89e877d2d9f706d49b5232f76095bfebd93a01ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f81d6efff6b6eb81c7c486f77e015820075ba67abc8f578299022913fc4955e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e97fd3cbf5dd863aa6ec8d04ec457bbe8a99673c5fcef01438801af9216ea49a`.
