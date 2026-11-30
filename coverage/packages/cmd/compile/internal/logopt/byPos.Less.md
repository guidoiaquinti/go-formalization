# Independent review of `cmd/compile/internal/logopt.byPos.Less`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. File order takes priority over line order. Equal normalized positions compare false. Unequal columns break a same-file and same-line tie. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `b2bb5d588f7832a20859e0b4b7976a15588361c48d137270aaa7f5c46325fcb2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ae2f23be4f60126c2cd95411bddf4069fa814c678feb5a967e3617515db918c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `731b77a41101a7a6f765090d26a50a47ebb09843128e0ad968b067a1e3981cba`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `694ec26631fbaa6e4ae2dded2e2b4d09a7494474fd52bed867b9271d37cb6ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d59b381c01b26245b37351d7e74eac44fd299b5de75ad569f52815a73f85192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4118638e0c219f7c1093baa81923cdefa17f8ebab6a02d01cf6d490c9ca1478d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6d832c283ad609cbfddf15f524c8e1b5e02d92e2036a32950a03d1835a5157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66eb74438e37b49f44c84195d0ead2c0d11526cf6af852a5a7f67435bdd7f8fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd1653653b1e0a9cdd2d2e0e56b0c0254c05f8f268ece7cb8c0827d081fd42bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e113a747c7578e01b43bf02d97a70ce212cb186aa08f66abb0555b69f2611c14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cbcbfad0287094784ab73d903ecd447bb737e732b90d75cd4c270125110a4d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf93a37ee2b2571491bb1f625ec06c01d02d276196b4e72787b39ea1793247a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d27dde388ef82c06b908c65c7a72a210323498868484180dc7cf39096d5dfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b20f9920ac651af61f6debe2e59ed02849fae1688d6f739e67430d971838f8fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc0a1731e01ebcc2564dd619a2a08dfd8b0a6d379c89e89b2ee49219b7d9ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5914369c9a46b1be1cd1455574bc35d4f42e3a2be8eb6319cf1a0c5f55aa6385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f079eae04262f655840842cd3a024b8414a8e967ca6576328030b1470993f787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54740c85920b9faa8e03c8aa6d1524a066acc0c60ebab3610d6fded8593962b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2013e808f8da7fdd70b0d88185bea3ad6e1578f0aaef8c7224f38245eb4cc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b85dde6dfa0d873d8c454aa41ffdf2e9963829376f8352b4ed24f2f262cecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f8a67e8ed4538bc2cfb6fa15814155d6e714b24494ba54afeb33887c01f818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62f92df3dc45bc10fb34bd12770fe161536d257bfd747158002485b8ee25762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5a994ffc0fdd323888c25f64a22364aba0f3477e2e25d767677b81d07ffe29e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f80a098fc6f1285e29df8ed7baedaf99c0485362080ee419166dc83b394b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27beda8f8ba084284e729c1c11450e921ab6c29a2819b7a4776598bb6608191`.
