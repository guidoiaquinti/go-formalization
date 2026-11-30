# Independent review of `math/big.Rat.GobEncode`

**Verdict: FAITHFUL**

Reviewed author commit `2217c4c` against pinned Go 1.27.0. A zero value with an implicit denominator omits the denominator byte that an explicitly initialized zero retains. A negative fraction exercises the version/sign byte, four-byte numerator length and separate magnitude fields. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 2,592 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject ten incorrect observations. The native run exercised darwin/arm64 and valid encoding states.

Run the [reviewer control](../../../../difftest/math/big/gob-encode/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/gob-encode/review`.
Evidence SHA-256: `1e853059e6e0ff9bce6532f5c908f4030bc7878dd5d037c583cb27b17504b65e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `17e5a05923efa6f771c92d9c373f3aa87c39443ce70c9a55c6f8f10ea9a96ca8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bdf9ed1a836f0adcf5dd28f95bce1abf91c770fdfab29cc0a6e41d605b8efff5`.

I independently replayed 2,592 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `41d4221eaef69975507d4101bc310ff7dd44bac004bf7468d325bbb19642b01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51532eb172523b8ddf96630bb31e7ff64c4a14e060f1fa1efd24c5a370219ea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `204d3b9fe9fa4273bd9e5d741aecb0d9be04850f02ad78b4c473766fe8d17a4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48b47efb8f68092a18750b4346a16695089e35ac459d9a85e7f633e3d68d336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629a359cf96e86a8cd0be4d4babd7e0916a29fa42274a82d6a8130535fc68420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb4f303e66fe9493dc5b530b4cf45cf6d4de43d8ffad2a611f600b3455726cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3287767d02aeddc47e3c9e625c3b1dfae8d2ff6c9f67129dab391880afca1d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aaefd365f4b68e9e10e11dd5a8518abdab91d94de55021af7b9718c6eefdebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de3ff81e765a1226b4f292aeebbb7087d1d2f0490b304b2db958fdd869c1601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa53621c7c3f863de1534c5b53d12ab8a599aaac6b0301fc36ef2c35624b0d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b05626183f1dc73d75172cb8cad02e297c16e006791d3be2861b896457e24806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a6b31d7f3f20ec0f7a781203aa30f9785a8275720bfd584f5cb4c5c2fe61929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f29bc268c81b7af93157b9163cd019dcf4ee7716f5a1897c1a1affd79b471e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4338f97212b7c08fe50cf98f480a639066c211f614f9de4a75641ff1116fd99b`.
