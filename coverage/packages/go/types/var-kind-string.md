# Independent review of `go/types.VarKind.String`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Uses fixed names at codes one through six and unsigned decimal in VarKind(n) elsewhere. Native exhausts the uint8 domain.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected returning VarKind(0) unconditionally in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `efb56d3d0712cb08d7c2a023149632a3ee327e0f07b564ab1a717e2f4fde45bd`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `be7eb9ecad90db364d652268eec5227487d17d357e7a1f0df015b58920eb5b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d32102d5a08228086985f981e0aa68d3d785617b6eb1610972530aa9e028b28f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b352a1dc5c4c359544f4826127b8caf027b5f1e88b4ea13e257dd3b08580162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b0cb1ba1770c455ee827523bebb9b371bca0faeae3c152bf87245482b9efc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3945b1ec25a3084d0a4ef7414bbdf36e05dd3a4ea0a749861cffb9b5b6ea674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a45e3a4e588f0adbda12bf1230cbacecd7b5d237df512fe6879238738e66468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efb566860addf5ec650960a2ce9c1a32a4664fec3e85c22c15f722db6dcddb9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15fa96ca9713a309ad0e03222706b8bb70b8700ca913e54233ffe93a47f435c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `769c3af4fab2bcac23c4e2b1340b48c0ed4effa2a1ee6a7940a077a8d5dc734b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b66eabec42ff3b06abacd04e2e4f21357fc80c87c76f93c9e564580355faee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8cad5c115cc70d0359c450ee5692ffde03ad956da4b636711027c00b679bd15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `929fbcf2e6bd897883e19fb1b8a98dbfdb546338ad068d66d4411e1868d3571a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e26f6c9f8144819ecf2019e29e9a46c64c8dd41c806e76856b916ba19adfff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cf40c1c49c7ed563c7141c0cd2fe69698c62bf32458696d4221c3eb251e4f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f343914629a6334ee483bca94d115c04479cedfd5b05712f2524b51fcbdcc4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac2fd234258c1693d77ccf4b09e1db4c8535fc16379cdc7a6e053ea0fd88379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e13bf5d70bfda1bbaf94fd1c39507dd9f8c80a7f1a011303bfb70d7ae99ee79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f704653a4df9dca2190ed5bfcc4b3e6fa89b4bf76cbc37bd4113670033bc8671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75d39bf162a867ce8212b432082cc4d0322d1c9d370f37377f85ce04c2f5306e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3ac0d19e3357146f7432a47bc04609fe056c074c7ab2648a8697ab6fde3468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f97098993aefa896f61130d912634c9e3124b1e528651164a94cbe48dc09a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846d3b8376d192feeb566b9971479e059693b334cc7a756d9254c3835a03e07a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed705dfc6ff722fbc2e346dfeb966756c6455227b68d160326bc6f073c131048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713fde66cd3087e3bea532d252a4d6e85ba1fe9fa0ef120a2d372e16a1a11b6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e15fba19710fe854a9de76e1eb1ada718ab8776a8eea51fb0b022fe1c37d5229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eca1f69628b7b3181cadf34df3a673fe2990c673319364a69a482eaa9b50264`.
