# Independent review of `math/big.Float.ord`

**Verdict: FAITHFUL**

Reviewed author commit `2e30e3e` against pinned Go 1.27.0. Both zero signs have class zero. Negative infinity sorts below negative finite values, and positive infinity sorts above positive finite values. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with its oracle on 2,916 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Unsigned comparisons run on finite pairs. Eight independent literal fixtures reject ten incorrect observations. Native review ran on darwin/arm64 using valid nonnil Float states and normalized 64- and 128-bit mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-order/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-order/review`.
Evidence SHA-256: `ee58bce71662faa87a99765176815e5ab5ebb7efa2630dd27f09bfded6f5b214`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a54f8bac3c493d5037f803659de5c34133b59e4343418f75120d770d9eef5bcc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `96ebf7a3a646b31bc9f29997b73a1fb5b217a488ce19d78b56beb05c59c966c5`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `56075d6b8e4c003bd7c149ea9806f2022fb3ef96b7086530cbc3045c3b5198d9`.

I independently replayed 2,916 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `7083e2d4007ad4f92cf748074ed22c812cc496385388985ce889ad195157d3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774132701fbfca64d15e2962ec47bcdb71088c6d466859ba9cd26e40639faa3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309a43a69aabfef54866a3fedd6b058a91c62495c0c3bb6342da77d5118ca32c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d692077800fc6bc4e36a7bc7a0aab9248bcd972868dc7bb961c9ded03752f0cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d38f10a57bdb53cbe8b172df75cae43836a33ca9da873223f4eae60a8aedac64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f18a34190d5cff1f1a02a59693649699797fbaa942a222f6107340c652fa88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85aa41f14150078a39f6f33b6b5596cac8281f302927540bb2a19a4cf7eed847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612b31cebfc63f336125f700912cb34717c872291c51bf5e310ce426d5a21846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2007753a228553aed4511298838ff3848e1bb5c4b4c08f38952ea1d052556ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81ee10197d12335047c1db98b4ba59855e8c9f72b75aca08885751f084c55226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f2b1e45109ce4c5147ad8e624ed45b3070a3659e3f093d612baeaa9333e9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e6f000d4eb779f4c6da1a0afa0436e67ae01844fba072bc3b8537c21c657bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0922cd85c0ecd697eeb71dc1eb2dd5edcaf5ff9032b69ae5787d802315b454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e49df762e61b5ddfbe8e7da87d50a35809abb5653c1d802877fb9805a2fa66d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b867a75fcb9aab3a2876dbbfb028c70b3b4144be685f1f6dfb1c3eaf3013e57`.
