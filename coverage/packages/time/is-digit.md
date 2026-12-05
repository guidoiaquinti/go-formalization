# Independent review of `time.isDigit`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Tests exactly the ASCII decimal interval. An index at or above length returns false. Negative indices panic for both generic instantiations.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected treating negative indices as false in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `1537c9da6e126769b28ccb2c6f24e6ab8efd6bd2093f0f6713e375e00348190c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af6c7352b0d06e0bf598dbf1e8dd5fd2568e23f5213877c5474b81af9a06cab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5fae892a80ba504adf1be27da841d6fae44a60a3e54ed805723c46fb5ad853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `724503eeae253054b9d61b821e764ee49db0b43acbad3f2842ad770b9eb9ebab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf0b2d08982521d568ac4a27519d73a2e7d2fe765616f20137a10fc9af0602b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09652a2bbe5f1a42908881bb190d184496a0e34298e12ed8e375bb1b5d55b47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057e4ec70fadfc6ee4e80d18632e470bc029cb8f7db72dcfbe335ca2186ed335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c23cee880b9c4d341c6f07a8de915b69ab175ccf558476221816f4491026f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c25114a3b701d8bea2bec3568495c9a26b58e2c58b60c9a1d7b6d4404847d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48faa74385ba59d7fcfbf46be15449248c45c5213c27a3491f1eb93bb68f911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd96e9b200c9342bbcaad993ae80f1a49ec585145831cd64748b631f9e433ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9f32ca50a277e7c91da856a7b10e5524044745200c23e7f320960087439771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f79d240810146d9472615db37ec2eee2ffb22c5636f7f20e600b0b28a2f41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34bef55d976799780b90c99ed13dc6af61b33a3dfa6893ba3047fc51d19598c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65777ccc55f1c5af97a2f20be6c0647720614b0d1fa0c0375fb6ca66b6b137b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff3e3f62fc2b03ad13ca056dfcc1394091d1f673ec888c0b94c8250d2026377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16eb75935c5cbeb67f57b1c18e8cdbf3432f26fef41a5e5bf6ca2bf449ca2750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81402e81d73f55f74714fb6d83e8096202c0ea0df8faecefff40df0e78bb3710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9488e61954bdd914ea6c4341fb456dfe1d9151133de3a29ed8d3eeaefa097644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee8e21581d416455b5af54f6dcb34f58193b7ffb0491f26cc3ab013b3c3f8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0738d661a8274e862203563a87357e7146f1fb4405ee9a18f5eee5fa4a6fc802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70df7e84f4abe9a772ed18df23b6bf9ca8f475ec3c262512ebaf42fe5e35b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6515e2c42316347bb1a6fd04ac9b5bc199986fd90578912cd4874e52f4bb9868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6c3c0fd6eb689f79ce90393bf0fec0f449285e4d5c0cd374a852b2f9658ecd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model recognizes only ASCII digits, returns false for an index at or beyond the end and represents a negative index as a panic. The fixed controls include that failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4f4ff975b46b2bf437b80c26731a89dc79cee5c2057cc04917a7cf83bda0d731`.
