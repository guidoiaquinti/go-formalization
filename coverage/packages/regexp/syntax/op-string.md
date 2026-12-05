# Independent review of `regexp/syntax.Op.String`

**Verdict: FAITHFUL**

## Current revalidation

The registered comparison and control passed on Go 1.27.0 darwin/arm64. The replay exhausted all 256 byte values and passed ten controls. The review confirmed the named range, the special value 128 and unsigned decimal fallback.

Evidence SHA-256: `1eeefea99040ad4e91ccd2965c50b5b13f8d290b7a01a8892c22d151dae021ca`


Reviewed author commit `f56c74f` against Go 1.27.0 `src/regexp/syntax/op_string.go`. The contiguous public range runs from one through nineteen. The separate pseudo value is 128, and unsigned decimal covers the remaining bytes. The fixtures reject omitting the pseudo spelling on one row and signed decimal on two.

Pinned Go, Lean and the author oracle agree on every byte. Ten literal reviewer cases passed on pinned Go and Lean. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/opcode-strings/review` after building `godiff-regexp-syntax-opcode-strings`.

Previous evidence digest `15a4b572bdeb00374602c8f6c806d408e29d003a9aaec53ac58ae72a9c57fd0d`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c71200f8d1460942f125f44446ccc5f87d4d9bf831d7c19a10491ab4d9768f7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0aa8d864fc19933455bf8e4e2e560453eb7a36a15f82b4d610d4e1d849b4734d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d9bbeba0f04ec2f3ce901ef271747a3b5950f43cf118ac1e03dc0c5041ab2d42`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8004374a986686907407b390764c33b1b4a46b722d03b277765b748c90cdbf51`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c12cb45bf4d001cebd3de6b688184f61ee90d1870a8fe9a09843144467c0fa46`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad6299b291d2f044463a24f1ea495b747a4f50b7e50f4a69ff012ecf184a6a74`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d331fb9cc7641f3d29304fdb6d74e4cb1a30f4e380a228f09a8dcfcc8afec77f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `398c277fa0a3f495f816699ad2d7cf6b81d595d9938c776f8c8673c9eddb4357`.

I independently replayed the registered comparison of all 256 opcode bytes on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `e9db37a34c5e74f555630cf07bba5f466e9fb93cc66e949922a040e43c5a2e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f59f8a4364a90210f6d0bddde465c54b9dbd319e5aed5c30d36bf811bd366b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28955d09ff98485340dae6cdf0a0cb141c16dfeddf04ab1b19dd2d239e9fc1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee8bfffa9976d7329a0bb754154b35ef192c15a1eb7e730c8bfa2308ea6e7e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06721cdd4c21fbc24041e648222be0a415373104b6f5e162b72cf42f2e49204b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af5425e740fb6a719823d472c77559ccde31bbfe86cee3984ed381a1507e616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9182cce6986c173742ce43eb5ddc8bf06c262829382fc90c4f4272a1fde8aeea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fe383c0e28d84b1b0867c7ba03c47bc90c2135046d792902415542ff88235aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b717713b864953ff5ded2c48a1cf7f815ded584133443f135596cfec50426f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a894a2c34fc695d6a35a5ebf309a482c21d2035e981777382781253b888daa1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4aaac773c10dc266bb08e6183382744e31f1ab496c43b5659f2f4d1b8c0d598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e744ba242817e017446e9909f753732e08bd4b2b8e9ecfae213f6c2d263a2383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e41a9d0740dd695de33057fad4d02ead35fd472c3bc75594ddb957e5a9e54b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4050d8864f50d3627b8fae6fd6b8277a918899203b325e14242ec183fa3b6436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a5896af9d6c26b32ad75c2eb83a2892e3bf1ced214ff139547ec4d26105dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c0bec2bf1979d5095775b5d8289d819da35385df59098baf11c8a91b79ad49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6ad1d710e2d3cd1487681393301b3097803ca7e0c62c43c41e73fcb3f3f4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f71e0e68830f4c35620d096e4e734461272b06020df47b845222f5b18e97e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156af6feca273f89b47d605de4ce3ed44c36e838937b9c6f55def3872b926d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c9af4514c34026baf7bc3bca8b7fef5da955a399f0eebd8712b93ea42296d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22c145495d8e9de4dfb878f93beeb35bf4a6903aca249cd5dd37b990f890a173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c53e22982fe8d721ac5a0be6637220b24b615c1ef09d3d3eacf0d658b79feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8398334314c00f055b86bf034c6083313fb124f8982b6eb502a5dcbeea5f31f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e158175120eeb56bd0fd69ab4f806525139bdb85412fe72e47289b2a8198a5bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a82838762101b41a56a000064c6179a19a7cc905402afa81546c027aff060fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17436278c4ccb3cc2e7b811f786c2285f76455de9ee9a09729f88ab1002f1864`.
