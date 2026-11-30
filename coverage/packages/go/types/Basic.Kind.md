# Independent review of `go/types.Basic.Kind`

**Verdict: FAITHFUL**

Reviewed author commit `e0067b2` against Go 1.27.0 `src/go/types/basic.go` and the Basic arm of `typestring.go`. Reads the stored signed BasicKind word and faults on a nil receiver.

Pinned native and Lean matched 576 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal fixtures matched both. The control detected returning zero unconditionally in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/basic-fields/review` after building `godiff-go-types-basic-fields`.

Lean abstracts the Basic pointer as an identity token. Native comparison tests the concrete pointer in the initialized unsafe scope and signed native-width fields.

Evidence SHA-256: `9e99f06e3cdfcbec430a30e7dc06ba2dda90f8940b4539572a085eb2ee6ef386`

The current Go 1.27.0 darwin/arm64 replay passed 60,576 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed with rejection counts [4, 3, 4, 1, 1]. The overlay initializes the private fields directly and distinguishes a nil dereference from an interface containing a typed nil pointer.

Previous fingerprint `7d9312208ef85c4d1785484ee86d1ad1990647d688460056287ddf5b716794ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2922f6c75dd7c46873a4962a736d3215fd5d7d51ce98c6822397ceb2cec034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6ae431bba06a741bcc4fd44779c879467508219dc4df660d131553ed323fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec4d26235bfd5575f3bf4b0206bf4aa98f0c74d270e96e43a8c8308e9127c51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd564da907319a261e80f3cdc2b259aa5e2226c22bc7a25f6466a1e250022fb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ee3677b86b643506dec97cb2ce326701291c2e88878ae43fdafe2284d5ecff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659fa5e4734a23130a6f59a0daff65babd5745d6863e3c0028db8fd698e07a82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e54be6c28c0dd5222554de6a98f99a6f2e4fab885553b856785b808e91420c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f881e96b12dfb26462d836ea8dd82da23bc6ae69f9d527beb33bed938e628c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfcacfcecbe214d5bf988aa2a24cdfc0a628951bbd835510a1b88ae0c2ec5545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1006dadea93902d4ec6d9b2475f82e34cd837276b67d8df989c8c8ba80c8cdad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe0140ddfdf007f455d305b0698ce7198e5f3b9b6b6c9ac5d2e782e141e17b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e6eb74a405520d7c142abe8a9a68870e64d6a1b8c407268531839d139a47c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a5b5f7f069ea90f393b21f3a7c5394c883b781756edec42e8da4523140a9779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d557c159dde5647e6f7d690e75d4509d3bd4c9387c67b07b0b8a14cd5992b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e12460880e925aa36c96998a5f94df51b48e413c19132ff564e44f2ccbeb01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48e2f42a7d1ae6e1e65326cbb174ac2026e8e257f1cce24b0a06bf3eee1a9dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c4e36421f47e2cea1ec901ea23b2532aa78f8165f03a02d54a8f494252c4d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6167474fd8fa655603e78bb9021721fdb31f765969dd9ab5d75f5a42eb6f3ba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b427db66458cca95e6ce3dff302603058c4e0a050047477bad7ba739d00dd7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9cc266f21ee417f7910f2d92eead1ab3c5da9299153bd50c125b952a14a191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bdcffbde739a2763b474e9fa2f58d0efe2a302cb20eea1a2ca95f29f0cf905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e22ff3824159d152e625a3ccaa2590e40643f446e298f02a1288cd34c1c490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1282cd0a358008931f03172e4cd6823141690010d00c0c5759c08f3203c76f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e19f25682d53a5ef43fe867d8766ae19a4334aaba688ba190e5f33759fcd42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `360c7902402155954c1bde2bc2e95c8a7f15334459115f04e829f5888a21a663`.
