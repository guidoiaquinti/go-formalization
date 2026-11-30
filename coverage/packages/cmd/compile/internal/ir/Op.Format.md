# Independent review of `cmd/compile/internal/ir.Op.Format`

**Verdict: FAITHFUL**

Evidence SHA-256: `97068ef6f405071bb20203ae7083e97b9692170c252eb58b089820853170177a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1b9aed437c5df205c3b9f38a99bd7ff351cb3965f6e4acb7529a964f943977f8`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `5aba998f534158d5eb7bf4a597d8903a1f0a09793762d4248629312e401cde34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb14826ac2556381d220999009958de3bb7c957a47b52aa44df1446ed876a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16185b79769eb3d211166a2b6d0224935141bb4f9a551a4c156150f20b7a73fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb801c8c49cf10fe305080a57442dcaf495fbd05072d7dc9b2e4f8e5e8cc507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39431b22a28d760f120ff9ab8192b3b482f5ed86f1c323f7e81fd0a9fd28918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7522eacb925f9847b129f7298d954923ab91a84b2d180cfd7905b800c05a8ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340e542848dbe91b4f500cdaa4c3fbc852be78905ba608cd331842e9ce37a725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c042604a09960d4c8f4ca4861d2d48957c86286f24feba5f3dbd28e3c9d466de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58eb698873813f10cffe91b04ade196a3ac5322da5db2b34620cf9e5a063700f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb5cd8ff76bb1e7b51b5a101e0d7516718782736c8f18370aa0db1c1ab9c0927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2f4baaa16143b808571deb82462e405ba776d2adcaa3c62eed821d53653ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa01e0a69c8ca3df5c93e8d518f02007e58d3f26ef00cf1a3c807c2b74578bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff41cff9fb8158a8f7f214fb3e6a73a435b8217c7ced6ecce29424438ddf58b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee2ea6ffa5cbf5cf3bae0cf2a4d0469ebf7373a507afd202ebd7cbb5999cc3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99768e3e007c1bb39bde42a74d8dadf4f554776828b3f45dad6f5e54190b2f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9020cce6eaace8169adede9057546788597ecde4dad1542fe1604cb040bfee08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008a24fd898eca850808d34168f21b6689d641796de081ef2edf9c6e4d2c09fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3222d6f544f38f53c1bdfc559151b1f2fedd1e2732f12f6829ef68bf09733fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a809e274d1c5c52001d1bf97306c3f37cf4788426c9d1317d5d3af5a9f70154e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd4d6c942eedb3d7535e37eaad52a69bb4d13b93f519bb1a85d30e1d9e36c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84232f1bfe148f7d6ba78fcae270b0f7dbca604dc300cb8e568a36912d86d5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa925fb55f436f04a78b6f300f44f1185c2d35535a936eaea574973faf1e76c7`.

Plain v and +v select syntax and debug rendering respectively. For a Unicode verb other than v, the exact diagnostic includes the verb and the numeric byte. The native writer supplies fixed width and precision and succeeds.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
