# Independent review of `go/types.Map.Elem`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/map.go`. Reads the stored element interface. Nil receiver faults and zero object returns a nil Type.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected always returning a nil interface in 3 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `d969c06a622ece1fd00b8ebae2e1dc0eabd5a1a7e6959d0ef9f6b63ee7355c5d`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `04d05ee514915518d5e166e545d6d2dc6dd156c4c6cf1b778c72d810dcd8002e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e403da40359a4b866ab822dd493e5b306cab46ab58363414a61be4b142a80ca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57046aae28d77629413548e4e88f369809f6f2fb83d4fdfc93958ea8eed09bb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620cb314405b0f219f7990483423a38c52ac02603f9d1b257af3b9020cb2bca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc6dffe79e3b18358a95b1444adf958cb0590f1f684a495f7d0e5e17b3403d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8361443951d1419eeb850b7e9663483617fb38fb03a9a2fd0b584eeec8ad6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dae47d467e6ef80733e0242169ac4e4a51b1c60d231875c00bc4d3dd658d9f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ab811affc0af8305f051aac7b2e01c8f816a282a0001b325c5b859395e2460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721c17416d616e62e6d7f6d004a0aa6d2dd755415f3251a36c9a1bb89c708c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2508ef48658ecd901bc2954f654d9b0ad6e1212e1b3978b8222844e8828851f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713a8a58349dd6da57a037fd23c47d7bab7778aadc8bd668398aaee21ae80d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83ee6449e9f7377c34a5b20c787a6852a15955075e9bbf72820c84b7ccb3cbb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9843acb319f13269524b49b9b751e76f932fdba71e668cc04a2a8c0b0de22ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0398196b504e9383450eaaa9c7e9b9ab5d3a98759264a73c1e0f7401df3dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a04c23b5939a2a48f819d571c30a91e29c003803d113b0606a3bea7dfcc4a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30faad1813ff1cda3ec8606607d4b94bf772ebea423ac82c90a5a988265b9c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ddd2f0a80bb9750d6b3336fb9c458cc42c77b8db1f6ea29fb85c4e77a547165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e58f6061475f7dcdb5de2988b7d752396882dc1a6918d81d74ae67f7cf668897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8bacf681ff7fa46b13a1fbd2664a4b1ba52e67ef5cbe3067c6e68925872f05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6f1d098455a70c2b4da07db674508029914e28aac3ebaf49ba16fef36fbc24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba30f37e33d4704c82190ff471b890cbd24026b252347c4887ce23001d59cfaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc479fc455236e60b6275831e3b747d3926e42de81cf74bf452d66e0eb71215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83a726b638c153cb7b9dfa14c8680e2f6d9b7dac3f260d767c2c7da475baefb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd76ce43d05c7a74170dcf1279f6b7456f9d1bf753ed46d7ada873e4324cfc51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2d7887aca14eba86251d399f298b828e892652ea88d805ed14b99bff3ebe26f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd0226e7915666effa9e25c2fcd44fbb0c64fa5854c60411859264c808f13a0`.
