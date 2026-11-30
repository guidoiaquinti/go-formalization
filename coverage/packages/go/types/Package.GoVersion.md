# Independent review of `go/types.Package.GoVersion`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Returns the stored raw version exactly, including an empty version. Nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected always returning an empty version in 3 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `124caf30e2a8c9bd5ebea32c8c2da54a1d8e51f576b63f349856064e8d26880c`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `8934820ad1189a1c6597259185299c0f83098c03f281e250773ce2310ebc5166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b495f82c39ef3acf18914c9badf30b484fdb016aa44a5c394a7d50d0d28c232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `708066db8ce67d576d34c51ab457b27a31ec348f93932a946538c7dbbf491f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33dc116b66b27fda52ada71c394d17327f4bb6ef39448e33d6f86de4a069589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dd0c402ebab12c6389d3867bdc5bc8448a1dd71bb543ef8a46d6f681798292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b48fbeb4fae1194296597bb475c1d31d023920d4a02300023c0f5c3cdced9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb99b58d434ba7f31d88b8ae595143ac042cf643af93ea5838f0e485bda02d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fe0f1e4530a07f83a8bdebefdf6878558c40614deedc99492016d770856e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bfca3c0a0c4101e7fe7c7a4b0e7148e865b45cef26b41e0d566483bd51a72c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba180f2264de6a8297e40aa27cca43742f4a232a4bbc0e66ab140b17f79cab27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805871257e1e63993e9f90ec6e07cc6161613d54cd41ee6619fc520c9ec1e35a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69dda80f86786c04ab4b407e7479149eaca64be4089005f8c73e5a45a8dd0c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8ea72d2de7340b601da3b4a29adfd26b1bff11c748d2adc68ea5c58f10c1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8580f0859f06075677e273135267bf2578e8323c23dfb50ac0de54c5f3b4db95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff391d3f6a94e180c77e384ecb24effc5487108aebf8c304220a4746cb2f8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe00d6f698d995fcc2353b0a8bf1df6ec6e9a95a26f0e43f8c3f5359c0ccb49f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2893a815a0c8954bdd6c66fdd2bcae8626dcddc1101ba93ff1eb3097b9efcc11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66a072eb8e33df9c5cf2463dd61f30e42a19a42e11da9bad110416428aa286a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34c19b9ee07840d67adb8bbef79b050076b5b4b9ee716482c23234d61d084ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb7c50209dd4b2ef218fa6a83ba9966a3a9af3b2ca00f99cd7e0d4144a28cc22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b36f2b2dbfa55cff11a0d434ecab56dbc1e214fda7370210d89bd0b46a1e3ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569952c3e19467f0d0dfd049bab1d4b2b078e69828dabaf8dff392ac2c8b6c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ea588c7dede164bafa927f6a65fcd4f541ada01102304c248936dd429dea2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3519878715490c2b5e6beb34004b0c13eef52da2ca808703adfb516347a920fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e578508291c005b7764e56a530b37dc1523a01338d7103938328e1fb4a9be12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d557a63307ad887a72b6805d14e3b289e759cb58245805a16ea8f44b97625a64`.
