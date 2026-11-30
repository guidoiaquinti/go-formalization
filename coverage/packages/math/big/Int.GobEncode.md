# Independent review of `math/big.Int.GobEncode`

**Verdict: FAITHFUL**

Reviewed author commit `2217c4c` against pinned Go 1.27.0. Nil produces nil bytes. Zero has only the version/sign byte. Positive and negative 256 distinguish the sign bit and minimal big-endian magnitude. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 2,592 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject ten incorrect observations. The native run exercised darwin/arm64 and valid encoding states.

Run the [reviewer control](../../../../difftest/math/big/gob-encode/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/gob-encode/review`.
Evidence SHA-256: `112d8f1ec5635e2c5ba75be6148833e373715ec474615ffb2e373d6ca289dc54`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d867bc29c30cf1e026fba02444ac8afcc9e3ada57b522d20e3f458d65e03fa7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0196e751f84255ecfea1bd2a5f2cf065d8507c31331eb44ff5a8f007c6edd7e6`.

I independently replayed 2,592 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `2acfb31d9978b4d1af4d86953509cf6e0995418adb37865a19e99f560c719ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `516d5c2373e21d2842f1fd62ad7a639225b48c937da24f5d5a47fed111461b80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d70f2979499d913c022211546653d0536e0ac706abb47b4b363525a51d4604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7aeaf6db10d3d93cc44fa35fda8253dd55cde1437e14ea6814237fe1d62a0b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcf54efdca4d56480aaf16a75b2982f1f6ec717ec77fe0bb8eb982cdd7a4d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d080cf8acbff196cbe7b5f01181df6b14d215b5e84895bfec9778dfe5dd6c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d374d7acfd71b70c04147f530af3a1486cdfc1d44b7863de3939cdae5c229ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2caa5d8e0da944c6864353043ebbd08b71937436653dfbb7b0adc57408a6819a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24dc89ca3ca82b47eb4636dc6496d18deab76504dbdae0b60d416d631434ddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f098085cd5043f8e4b6e65be270cf259a12777182a945353c6d291717060b326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b8cf50e4f179c58f402c52344aa5b7486591255b619c04dfb663bf370562c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea46986d4e5355bae208e41e35b65e384ced458aa403b03cd275de3ff9172a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f9177b30cd1a4fcf3141fbc76fdea62f7061b402656a01e411f6d15b43f680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33352a83d69156782f12f943b2e4a71fd2aa864e02ec7afd966baf05f761e8fe`.
