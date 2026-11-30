# Independent review of `go/types.Package.Name`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Returns the raw name exactly. Nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected always returning an empty name in 3 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `07beda54fa60ae7c4f6528f3726f2f6ee8190ab6f1d781f54589daaf86551a66`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `34ccca90779a2769d8fe89929310bda920e00e1f207efe0d7b9e2a5c99dc02a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64044afde60c10e020c7f1ece9d6788675bf8cb9a9506649473096f03520264b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f3a693161903a0b12f7f6c3281c6bd138d1c6ce05e3becff09a4348b2176cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65a2123a02f250ce6314352c17900f78c7c2687b6b98ecc9d35a6620e0ddc26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f43e651903770307cb2dc206e9ddc439c9a5eff2c1a2ea995a51b7c917086b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23da75bd99297b5f3123ef8b87ee6661cb0a5235243254da2874d857b4b2ae71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `173e608af70e811a004b2c294c25385ef00790c326455bc0a018e83f360634f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c26c9cf3f49a72aa9cff91d13f8e972749aa0a69c2a560c239c0517894b9c0a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55e40d4053f6df3dcf0a075adf9a0a9d09894be1b37a72ddad223bd7f8fd373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d59ecf397b85a878cc17f18cb726b1b207f81de61a0b5774f7a11af9eb2274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af927cfc079474114ca81347b1fdbfb56d72038f0d8fa814705f54f5fa8e2ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906c774ad95969e738dbd0e1f3b967e74ee49a700f9b2a9f4b7e3b37e4b38618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2481a1a00fd9c2cb2cb9707fec4214ec251ed7c977cc21a9ada4d902e9c5e79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e40f8f90bd1f0d90b2139f7de2b809285ac6603f95b93d39d6613251486519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bef8da941005ddffb5c4f707d63f4d73eae239987ba1949c97cb96901e87466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01859066549d778f6c67070bca4182f7ccfa78502e3f8fe4dfb3de26beedd97e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f81790c186462e0aa96e752b568c46b912a0cd5ff5facbc84851702481ceeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c01d2cc0822fa49b911fb78bb462362822dfd9a3d44853f18acf215497f57e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc63771839873ae0a15d00103e7df97541fc41ab1af1525fb97dd24b94cf6ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf3e2a9773ceb9ebd55e6387319b8b73690d29a00bf7c65f6bc5ed15360b08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf703c66731b387e68aae6956088e9454afd65207e3f5770ddc2c42ec677c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79468e1b8e45793d04da8697b15d8baaa570ba1dc598f091a0b7a7b7ea47b6a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcbf9644d5f39ce199b6775c4f0d3261831eeaf1a6f89159f8421a66510dd424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707bdb1047e152f00fee55f3f746bab38e6faa5a88a762148b7d87e93018a93f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a174a7241394a458d018a0d29f320187755bd99dc25e6b948923aaa7809eb99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99681827a5e80d123f34bb6f44c72b97b392185fb3542056c1b086842a386eef`.
