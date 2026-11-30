# Independent review of `math/big.Float.Cmp`

**Verdict: FAITHFUL**

Reviewed author commit `2e30e3e` against pinned Go 1.27.0. Negative finite comparisons reverse the observed unsigned order, opposite finite signs sort by class, and signed zeros compare equal. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with its oracle on 2,916 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Unsigned comparisons run on finite pairs. Eight independent literal fixtures reject ten incorrect observations. Native review ran on darwin/arm64 using valid nonnil Float states and normalized 64- and 128-bit mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-order/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-order/review`.
Evidence SHA-256: `fcf0bb7d9999758c0ba37b0156a1d003bb7b5fa5716b19c29cf43dd1712bb2ba`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b18bc56c0a16de057b666cf27d24eae3e34586cde91562b832282a3be16f34ab`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6715a9219b9371222b9d63b35815e5d4470c2d8c47d25e88cf765e0006684278`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d38ed0f5997643c09382945b29879b343f9bc9724a6f8fadca8e3ff3d9fe69bf`.

I independently replayed 2,916 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `5de472400ce0f556bce5d193a2513c7049c4fcc55af56549314c9f556b523263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e47bd9778300703a60d43eac47812cbfef45af130a2c613b492e98dd1519b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f453292db006b848b66f817076688d97e02ea91a6fe1e0a997bd39bac33e5517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b75fedff363a6e874f1640afa589fb7a410e11304c1dcbff4e0c03ada17f4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a84a49517af6679751984af5757c43420c0a4d6d207f2e8d9fdb9f2f1dd1c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e744f8e18da8b824cfc27e6a18048e34e140aa3fa968a9003aad276b246a1b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70fa4dab22991eabff9c2643634438255495ef075fa719e21ad0ca27fccb5aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84cb6a27549187f2b33a6ef7a574779c9b5c952e5eb490f75fcd62e61b71984a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b514e7f3393a1d7c7feca2068c42a8aa0c03cd03046a076decc240529e61db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ed0b1b20346c34c0131d6852cb4f09de6bbefb136f9b3275cfe951c0b12df83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb2bd8db7cdc4edf422fe2583dd7d7cfeb9b251474957cdb5f35bf0df3d3663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc02ff15ab60c8d4e1a4973b4215e11b6199aafcabb400bf322461c9ecbf9a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3048c41ced32460b81ae7585f4f03ed1bfabbfff56e0621ceef6552bfd79b79e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a902fa8e0143415a6502998d099ed70dd6638850535e641a029391c15a2d7597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6442739163b76e8ab9f0dff822508b07ff1d78d2091f9507af81e27384236d`.
