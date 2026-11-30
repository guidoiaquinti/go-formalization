# Independent review of `cmd/compile/internal/abi.alignTo`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. The alignment control distinguishes signed upward rounding, zero alignment, and a positive nonmultiple. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `72346c4551e743ea3b5f4cba2c65516216a3ed01cd8246795581e9afc2fc009e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `41db91c6c01ed2d6a17d0102f622664e4268148850c0951f940d6ce26d7495a6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `55133ba9afc7cbeec96cc1b06e8672053d5571c39cbf2fda89b267a388a541cd`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2aded143473cef00be85796af40d261bbbff53610fc97397d5a734f0a198087c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `48ce6500a29ba3892e143e7118f186a33408cda10d651adea13996807bef5d21`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4229552b8228bd6c0613e99e188ae6f3acbfc8da54ff9a3655c53e4e363bdc2f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `97d8e0885a9216265ab6618cf6271f201e6294c82ba3c37b207e267a9475e9cc`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `02a533c806ca6b3ac389a69120d2a6060e7e9e238c5e33d5e52cd815845ec5aa`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9175cca732dd5538e6ce5d05ceb9c17c46f4896cade59560288d6a8cc115add8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `2dff571f921f7b91df5aa0f7b62dc8ad068bf611b1bc40e25849f756d3f808fe`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6241d6a5e1ee7a4658e2bee11863138a97042e857a36843fe3b216c523fe85e7`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `57890d3487ab58e82af3b69b04d8b894ca756b7bf9b07e2b625db18ff5b5d2d7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `4776c2884172746b8ac3d9005187d37cd322b94453d7431ed4a3588a75a8ce0f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `23d2476ce01e27a6ed9425d21720055b05fd5a4a33790472f8fd0ede087a5544`.

For zero alignment Go returns the original offset. For supported power-of-two alignments, the mask-based rounding agrees with Lean’s addition of the nonnegative remainder of the negated offset.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0941bd8830272a65eb3350a8474864124488f6a39893752960402d410a988c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1cfbfb5fff69196d37e9b7d1127ea75c99ab048b80afbbb34805ef0566dd78c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b1a0c9a7ae75b6a80f29330a51c5b4d33c643c18caacea42daa802d0e7bfb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d87accdf773bdce2913ca60d1738cbe72e472857ade0de20c69ace2cae7de8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184d5e8a4b09e6b7c520c64ec0715504c88cf02c3a0bcd75379dcec50a6ac870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcae45ffcef285739f0df36bb10146bb8994ad80a12e63b5bc28e12a787b3af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49497d1b1d1f87f8963bc90922f6c6f50d2e7603a2db028e5ba28b43c074dea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1650ef26d4abd9bed9c133cdfb8a4168294b26408dd666986b74fbadbbcedd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c97011686609a32129ff54969964f367ce9c637d0e227b4ca1df2fd389b27f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579e806bd61d13b52b19ab2ac8f60fd2bd14e0e03d3d0e6fe1886463134c814a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50836c5d7f5a3f81f99409fbd3112ca224d21e440d72f2a8aa70fb2b7b927380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed375aa8b8ec4000b9aed2aa4bf039d1b210d5d5206d4802fecf96b2c922f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eadc7fa5abd27747a89a1e9ea4551be047625de5d59bfad189186ce80a32651a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d388f8403f070a209d8aa8ab22cd889cb90e4fd308d8102aa1936ccbacc52e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3be287cd8fc6b9c6bb2f96943575540823fa97498bf96142adb580158a975dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a57262a6092200264a0fdfd62f00ea4c4ca32edad90cf77abf4816a28265e13b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244d2f3368c7df0b27bbc8b8124adba2a9d7d1d13fbf06883642abe4d57e6a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f64084dffb815c41823f96af5475f8c43a4e42fe34895bf25f88e8a94b493394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5cc401b6b99b7bb5b9c9a2c0f7f627567fa17cf696c30819d8b53e08a429897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7f89243e5bc93ed9901aa76fc49ba4f37ffc48e87726c2adef6d26ea8d7ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe4f669f660e3e2439d1d9847f4564bf061c0aa3dc2748debab4292059f2c26d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
