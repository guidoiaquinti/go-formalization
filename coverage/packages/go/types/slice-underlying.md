# Independent review of `go/types.Slice.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/slice.go`. Returns the original slice pointer wrapped as Type, including a typed nil for a nil receiver.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected returning an untyped nil in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `5d152701fcef7f0c5f55e8b69e44c2f1db1695cd7c65f6ac5a0e496357da4ec0`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `7a04b7cc6e7f1dddc66acadfc3b16b718d260e4f17a9818085ca1e38418daedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49d5c174e1d560e53bade40d0973b29975062adfcfb6b89aa056db65d0dbb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e6e7239a23bb4ddc6d90ee7de738ce792fa720f5e2952f2b76af2a966dd932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1199183b93a41bfc6635580fbe287e89e1b7687641fec13b9c52985ee371802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af9504b24ffe8ee60cf930f3109628c0e57a14671873dfdbf2ffebe45fe956a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1fddcb8a1b77e661860a59798fc1ca2eaa4dc55db48a6b016973d8b1b0cf9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1259e60ced30da5b94269ff55a5845b39cc4ddbe60653b914b1dff355b178c50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe87c4e67cf90ba62b720be07b5377d74459246dadec172c8d247f2913f3ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd930499d935435741cd9592183aa00ce243f1e371f613d10cb8c062e2ae249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170f4ffa4006a42cfce9143a657444ab82a9ddb5220fdb9090529241b5adbdca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b026a392f249a3a45afcc5cb0b344f8b50414a030a50cf081a2a1c0acf13c3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496f8cfa8434c881836c6012d3bb675984cd956e70bc84e79197e3950f3c56fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec4733508b0ba7a220beba48b0e7692014142ceaaa6bc424209f4105b302e1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b915f38333b504f55a79f61094f8ac4e6859aa31c35a6307f86433446efb31f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `342e12333fef45b9666cf6b2bde7496e53773d53e671aa42ba6882d804b3ee05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `818fae2d6428937cd952cb483f81548b501a4454c0e0904788a078b577f4004f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25b4956ced39afc53dd8b3ad84ebe4d4c285782b23c8ebb1c8fc2dc79645aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92048bf25a8a86de5e8667ab88a63a7895a808acaea66c1513c4cfb3279f25c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7eff07a9338a01705a9c76b0f63a40c838413bf58a154088830dcb62d3dc395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a2583103aa6977480021e4b2f77ba56130f11e4d47cb49b2c5995209a1224a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0e9b20290019c329274acb28b60d53ed2ca499caac6ca9c6130e629e5f7196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638277b66c770b87e044a7afc2bb5f85b51b52d9404c6b58a919ffe5db8b24d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cfbd039e48bba1f8f318452007ad783b7d34de63d3fb4de20cc89a49aa0687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97be7820ee916deba3fe2a1a41df107bafd4fa3a08a42ce3f53a38c42cdc9421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0ff68a6fb9aefeade4752138917a592a0cbb53ef83f77c23e97cc875825ace1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d038820ef74fb2bf1b632a8e4a9d597814e6511a740bf78613ac65cff6b320e6`.
