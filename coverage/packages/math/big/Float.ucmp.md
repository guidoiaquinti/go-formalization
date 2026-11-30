# Independent review of `math/big.Float.ucmp`

**Verdict: FAITHFUL**

Reviewed author commit `2e30e3e` against pinned Go 1.27.0. At equal exponents a wider mantissa is equivalent when its low limb is zero and greater when that limb contains one bit. Exponents sort first, and the control distinguishes both signed int32 exponent limits. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with its oracle on 2,916 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Unsigned comparisons run on finite pairs. Eight independent literal fixtures reject ten incorrect observations. Native review ran on darwin/arm64 using valid nonnil Float states and normalized 64- and 128-bit mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-order/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-order/review`.
Evidence SHA-256: `0b94a47936ccdd808b5595bfbc817248e2ead4761efb72502b40cf760fb9977a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a78aa2bf985665a08df33d1412c7927f68b10208271292a4aafe3ce4c17b6716`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b597f6192bc0e43da1664d9748a6e1b16c7d66674e0c21029ddfda7267f2f587`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `44f38afe7103a1e20e3ff62efcdca54c290fb4af63cff787f61e1af435b447d5`.

I independently replayed 2,916 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `cbe0d81db333c7ea4461555003d258934b4bef8b0fa4b79e6a1daad21779d8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4ffc09ad5f35b3416a78a51250968b45cdd656ab7aa2dd59869392702c543a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b65c0b4c610696c96f801db49917795678b753b3f043ec6e7b4a0b2b526ba74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81882fdf122dcbd0b2553a760cb3cb4a29516c7c1e3a0d985b74485089d19a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef9350596025a29a97cc9c394fc515ed0b7fcbb1a9d9de3c6847d6fd240e26f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e30fdee70062dd79d4d62394d0e35493b773e31a740776404bc3dba6566d976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0e3d23da7f4021207e68e22419102f9ded526c2ecf387ef4c1237fa131a811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3548758cbcc8095a3c4f0951ca2ff60077b8c835a03e958f3793c84444d64f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `213864918eb73a48c8aee86ef57667dfd74dabbf4cac017843929ed7cea46b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1748342b03f52c5647f5b6d28aca00f74d1191255f815d51e726accb604cc5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96348012ad63e3727a10751d70431751a44b18926e9f607c4fdde85d6d9082f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10dd5cc321596ae4680d0b7e83a0fff57a400f4b2e69a1c6043e4c8f979b3570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0ecd6b86c858ad4d321789702d91c7c55e03542c92fb2a2f4de55182eae90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14db9584369c06d9404282081bef72b84b1a128b3f5ce54a48a0eebc43d42cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7bdc2762bbf2ee0c0bb84830107200090ed050772c752ffb8c3cc287168b12`.
