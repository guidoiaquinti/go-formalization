# Independent review of `math/big.Float.Int64`

**Verdict: FAITHFUL**

Reviewed author commit `ecce848` against pinned Go 1.27.0. The signed minimum is exact, while the negative half-step beyond it saturates with Above. Positive overflow returns MaxInt64 with Below. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with the oracle on 504 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal fixtures reject eleven incorrect observations. The scope covers signed zeros, infinities, and the registered finite dyadic bounds.

Run the [reviewer control](../../../../difftest/math/big/float-conversions/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-conversions/review`.
Evidence SHA-256: `19b93ef9364b3d7b6c56d9bbb5416f299a3cd5ce24783f0c5feda48dcab447e0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8da16887cace1c7612ee26ef82be1b9fd510923037d03f155e88831f0dd883df`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e225ce475f585ba2e4f0054aa3a4d5eae7a40722f174aee2b747373a28c8b9e`.

I independently replayed 504 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `e74bbccadcbf4b171520377210f52d58e5793a3b400c87b714b3eab9e0b0ea87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bec14b58e334bde433dad6df28734af7470724d969d608f27a44816327dda9ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db482e01dc780ed5b88df595811f070260197ac5b82048afd91379e2b27b0a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc83a1d8e1458d274413df0e09aa08961738d1d7fc0d30e2548ebd826b66ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed21f80daf4f3d9bde32e1d64a5bb2a0772c47702bb76d7650a2dfda18b71dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af4e0a68edf37e3ea31554a42c3e60eb1106d67ea144fd94ccff1840f2eddc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a55ff7d58ce38c447432254c98a014bd6cc8b23e237e5c77c8251e741c7f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa072d0cf8242a84ef67df9490d6632027186bfa873b1d2b43b2450c0ccf45d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d8fb674847aeac42171bcc94e78b13775d2bb1159ee5682ee0b1fb71493a230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f1939e0a3f6fbb8316f89ff9e1f53c979f26887307f78da91923cd7e98b7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd5efa1a78dfd1087600a0487effa7586945ad2c5c9e4e8ec333e6da4844ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44711a45546cb2b8e2462bebd9ba5ca2c6e57a348c1c6e22dbd036c98e3012ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8fe794d421b2309145323cee96fb141f909ce22fd2a99cf96607b0eb49bff69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b943f45d7b7be7c6714991f37a27f18eb6ba33052f6173cb384a7a36dfacdbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60faab75275e66d43a9934cc4bcac72159d2c943d2c259db3ca8585925e8e957`.
