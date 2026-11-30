# Independent review of `cmd/compile/internal/ir.Op.GoString`

**Verdict: FAITHFUL**

Evidence SHA-256: `9dd6ec04b5355d05450b3915e7fe87367df8111bf5ae4d3078e68c5a5211500b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `400327a4092f193d29a2c0511a7c59e4cb63595a9c50472ce0b2e5ebee6ccf04`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `d10f18f5a7f95be7b4b21f624f204279b09ec62d5c6757bdf415eeba39894780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa34c7e650ca5f35ccfcdb14dbcc7aab8473ec06defad38288a6ff828acf366a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d2d6c6a5a22ebc75dd469777cb1f111bb221f87d425608ffed05d350f354a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b28e079a39c6931e7d74253327cfe462db0832c9e5a202f26111e13acc4beea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01da1dcd1ebef6cae87a4fa013ab34ed8dd52a05dc146405294cb797dc6d4289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17bcf0fbfbfc3387691b7460725f305371092ab47e7eecc2fbfc5178ccb3d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4b64afe480efe9ef3c36c523b29a075fda38472b0ab89a77d66dcfb42f9ae4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8340538fd8ed4ce0eef93641c779531af379dea23db152aa59ef0adc66e5a8b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a5a40f7f43d455ffc245eec9f9e6d4710240fadd1e85bf6b07d0ed6f931f814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a71d5430f8e9436f31f7c64823b58d201d32585a3052a491a7affda909b2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5a52e60d56dd6130680ac4bf18a1552d9add43b39f21d25083310d2220e7b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4839a9a2eb55a29d2b713ea676bf2cd6534f15899f9f395e2fe03935aa1acbbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f3724757575470179866b6f43f2eeb59b9387e7555a31730fd3ba50a45df1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247a4e84fab33a61b7b46f3ef8ef1e4ac285bb9729683f51d73cddbbb61a1963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235da912fd1b4697bf8639302ae945c8d6470d48331b76a9bdf9509e3e23d4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7467348e3d86edd8bc2c7a7d2636f97944be77766af0c408c52be001aa19d15e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db32890ba4376b44e04bb36da74d4f466d6880b54ad0350e29674450fa22225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62feaf2d51b1b97a70e5903a368b9250409617ab757569736f8ac02e5e41d433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab0e24ec50aa99554acbd91312b68a8fbec42be37fd76a45a605cbe832dc597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf85ac86d89e95e087495cf78ff9adab263dc0bb55f7be8917a79512bbef1a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703e5cb3e93e16c7810c868fa6e800402c87e7c3ed0b396c54b602379f23ded0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccc0520b8dd554b7fd23959278da360db86c3e1243b466aa5aaebdb7ea51971`.

ADD returns its syntax spelling +; an unnamed entry and operations without a syntax spelling use the compiler name or numeric fallback.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
