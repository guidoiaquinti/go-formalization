# Independent review of `go/types.Struct.Field`

**Verdict: FAITHFUL**

The source indexes the field slice directly. An existing nil pointer is returned as-is. A missing index on a live receiver fails with bounds, whereas a nil receiver fails before indexing.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `127a8be7fde16aa2b6d424b14bccb8d22f7cea4649cccb56e22179db579e9138`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `798ba79d1d7dda242637d0336a7bd4035433b57d9b53cb98d00c6a91f6d702a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9cf154e96626a65a527b207f0685c1d28bb7c332681b3c863fad3b099b24cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b081df04c0d6b66febc1911c2b66cb12659ec3611072297255ba5ecf53c3ff56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3d6f0cbe067b972ef517aa258e9ff2a9bfddc115a30d4e4cb1a8754397052d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a4992c339987a70b96474b1e50cda9575d2ae362b256648df643b99ee0ffdbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8b63b6fa4a14b0f0354bc675a189534fd7d08498d2acb09d6e0d9674018178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0a66e6026a6c19a20a331528c439616c88ebcabff07b9ca3786d78fd746bc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa87b4ba55e086dc19791f8ff7e26471f3549925c48e96cf5e83e66272c921c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b7a57a654f4277c867028a7e664d915949c939306a08d345c293729e51fecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa29b628187e302cbd63a38043b1e50635d25b314ade55d0946631cf4538d86f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e043c854cd576e5ffe280dbd6beefa53943e7cf4fe609510c5f1978c10008ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cff0d476ed8861b2a8410e0e5f1d7ecd89ebdac34dd48f9e2d3e231045b002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c30bd40b27bf0fd0333a75d45079748b9ab381cf90f996490d183e77cf766f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1fa99d2326ff0e75616b6c17b7aec8655166ae64a4c1d5e4c09c2508fa17c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f6c9eea1bcdc86a336aa05d1b586c00dba5d72e93dd9e3ac9a0ca9f5464fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf47f7a7c4920b142d535721ef56b54cb941775786517ca8472354053fb9b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceeaaf1b88022bbcb8d0b7af5d2c4510b434ce2cd3540131a1d2f3fcad5e2f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f4df3d37240f2ac50a1e428525271acb7e24efb8269f6629cd58097b51c90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5183769bc96c89d17c9af8b6cd67c71811dcd9e4b1d8211ac5939aa30563d0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fc24afc1114c01f9120c2c30f7910b0835032d7820659f1d39c81a6f618bd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5817400d563860eed7361d5adc5eca39abef68a89c1778e5c9038a9a9b72b3ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea46e52b4bea32dc8de6bcdd9db8778c5def9c4ca04cceb397cb3971d0bdcd8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90433652aafb60f64a1686b4d3df4b47b161bf6e3a1974be82d8a2f98fd43dea`.
