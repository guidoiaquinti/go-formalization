# Independent review of `go/types.NewPointer`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/pointer.go`. Each call allocates a fresh identity and stores the precise base interface.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected reusing the same pointer identity in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `dec751bd3e8efeb96de59ddd6e52a32f71de4b45c1763778cdd1d1aaa5f4d33d`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `cbf73f417d4a6423beff7ef3f818d1897de34a49af8ebba263a653e351e13315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0d7f358d9cbca8de68540f873a6db5abb2de647497905b2b29e629801a9223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f385c55ebc7bcd6227b14927cb34f03d8e7a05d5d2cf63568465927a3473fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36a00debb3b8c33107e4e92ecd334a8b75d3bdabc7fa6c58194eb94fb8a0cb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4316d25760e499fdd081e40c835aed43e46059c919ac84b33694007d762ec206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5205a42b8f2a0e3ec57a77ceda81df9c900a27e002d041d054f1ab287a728f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1982aa280fcd4c6139ff10a896f49737832a5b00a70d99bb8802d1a77b37326c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b31dbe771ea4ba5bc9bcddf40c5fc293a15f2164fe3fdb4852c2d6d5225bd4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62af820527531151d657ce884cc165692d2258de7f708b3a9c4f7d3429e715b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32a80c25d7c4ca5190181c5b5aa8debfa58605d950791c550b020f1b2dfc120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `174f36db75f88f0e7c039fc4c0eea3a350676c4ca8b97524a0fdbad29148ea97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86eda7bba6416d733cde8c078a769396351b64b01d1898716c2172496774307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f21d956b3d92bb4e1e23635a179c40ec43553ad4082290830e998f32f88b2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6c2446f4130283bf9ecdcfc3263590606c2b64f302e6526fdbf530cbb53c14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdb36fe95247289273f854d8f296970fb1b00694f65ff2f70d70d473076b755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a40d985fb2c6ab9f4a67eb388fa996457fb22ac7e780895bbad0015bca00ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7104e41fe3f31b8dfaf26846ee7cb5fb3ca79e11558f86ca473c2741ab253c2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9f17dfccc5e8fc351fe27154475d8271240180627cea9c5f7ba19e15a87199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f79dfadf33948eb6ded89a8dbc9e78fdacd31a0e3e7de00845bf2a42a6ff23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192578c097ff63b977153141c1590a2a846f79b182edecd50cfaff4c6abbc565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774631d1672662e89fb1f56a920e818fc754213d31fbd1d0b2a62f4267352387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7228b6e3cdfa07d1c5b6d0f15465a750104231fa9dd06dcd6e1e3dd76df070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `437042c32e9500a61a02ddd013f826b752f6519930eaa5ebe2ed2ebdf7d7fabc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc524c9f4fd82b82c430c91737dc72758e4ea95cd4f27367ee318a6362bf283c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4505104fd3b6fd7aa3e480c0946fb5a49458989fa16b521dbe39f979a85f41e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691c9cd313aeccdbbd0f26e791b4f62a6c85cfb3ca948bee573c5ea749f9f11e`.
