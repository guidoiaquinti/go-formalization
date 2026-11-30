# Independent review of `net/url.URL.AppendBinary`

**Verdict: FAITHFUL**

Reviewed author commit `e3f3dbc` against Go 1.27.0 `src/net/url/url.go`. Appends the whole serialized URL after the prefix. The control covers reused and detached backing. Native verifies untouched spare bytes, unchanged backing on growth and before nil receiver failure, and correct output. The control rejects forced detachment on three rows.

Pinned Go and Lean matched 603 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal cases passed in both implementations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/serialize/review` after building `godiff-net-url-serialize`.

Scope covers direct URL values and valid slice geometry. Lean abstracts allocator-selected capacity and zero-capacity backing identity. Native checks nil receiver outcomes.

Evidence SHA-256: `f1e7b5f36ad22af124f92dd53aeb1e9ca5bb71dfaac51b9b5780f6215ac5be23`

The method appends the URL.String result to the caller’s slice. The model checks exact prefix retention and effects on the original backing array under the stated slice geometry.

The current replay passed 603 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Always allocating changed three backing-reuse observations.

Previous fingerprint `4df65fbb716dc7f3fea4ded1f622fbb2f9ac72e7b0f2a33129a80193499288d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640cf68b47e780531ffd4b69bfd67fd72c017d08959449ef5654281f350c4c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27671c27ed320ca5290f8eae646611b2457992bccfeaa277de16d34cb07021d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ea4d47153c73639b41c37e03a6b88384447720a5981746fadcbc7f62fbb487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6500ab14da5d190930dae1a42147c02b500498a793ce4cdfa6c141bff0c90f4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5fc0e4dfea60881ce9f7024c28c031b9989751493cbd1792d7d97341b45472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d21bb6e1783fa45df340164279887f26c6c5143b99c32abf3356e59c168ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1800aa2afbe149300177f1bb4bc5112d02d93d930e21830fdd1274b79fff9a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4065ba1f19cc72b6658e90e1e15421efa013b1faa6e4a330ee6af7cc24d116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83fbf3ec6d0505a6352c352df6791718432adbfd63a3a93a843fc3c1babf45b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a843625b1825d308e9392e9d08f62d34af4063bf43897e582b9dfd1d7a7d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24bd591db13ae2d01fc5f93bf49b1da9e5d96cea7081c47fb704e69e353feeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08e3eef834f25682cade24200b44e7844f580e301d8c2e7d69260d853b4ec87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c25beaf9bb8d4f1059368cad56e33716a363d7ded3c012d273c0f1557dcf2cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `733bde420b66631d6408985125a2f6daa7c3504f04c01fd97ae42f5bd047708c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df075fbc490f721853b0b63f745ed90da65923afa8521a28e7caf6f770ecf020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ee67e75a02e270348db3f92a7933b41509bc9d9a271aab52187eb82a25c3592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6291bcbc4ef81573b7182ac0fcc7b1f74b62e61a0ca5364c9c0b19b0330a80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `814be8213af061bb8f14944f4df4948b872a664d231cb7887fbc8510c5a2b072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3203a1a004a0943ca313fec9aebdf87abfea7bcc69f05fdb57ba099b6925ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae6c36980e96b9b4916e44922548b30977ac26ade4a24a2bac4f5c5a1f39011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5adf8653bdb009e4da23822bbe7639d1ef38f26da2b96b0e152a4899b88f0b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37af919b04193bd096efb9828c83a98fa349ac01421532ecfa2dbaa341918aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d33a943d2f1cb19ba1b7f0d24e664de937b98a35fea50792ff90919782d20af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce8b063ffc3dc3ddee1fa87a5ce38a14a83159459f0e787077061126dc0515d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
