# Independent review of `cmd/compile/internal/rttype.NewArrayCursor`

**Verdict: FAITHFUL**

Evidence SHA-256: `e5f5c120f0bd7ef3014378c6fc7f3f9b067aec4d4f93b023a6041b9807c04cdd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5b725f9ebbfc84bdc5d7a67d1b2b046633284abcea3fe21bfb0068a1f763e17`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d8c58308ae4c895cff59564941cf1b6f3b5d85e44691405591c90e914d737855`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `51e864ad11c51d030cdb28052e91f11e37db41f0a7f73cb8225c1c9046ec28ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14cdc2f77713ea84be4a10c0e7a95013460128cf6cc1ed47a6c4e09e114ce1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8de593c96c16ec9068660b13bcde32569f2ca583b7abf19ca10341297395cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c14d88eb1a40ccb8e4e15f08274a6708569f1a6704312cd82d9932db075fae9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df6849c054b49b4fba081990d1790eac30bdccb2e746b251a8a2d5638d9392cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd27892d8c4dc2b7a735b33692c87b4a8a290d93dc4e24fde7e76279193a6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf3c3676f4246ffa38856c2dbcefde9f4b0a74b72b5e111ed5360db8654d722f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5d22636339cb219c95d6aa1b627c76010b135307eb4ff9e691f383d9472dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c345536e149fca6912fcce51ea1b58ff5be87ebb0247d65130dbd6f29e2770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24cabce3808be22bc65f69b5b9582e5f4e65005817980a547f1cb011d79ff10e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69a7267cb693aa7e5077a8bf17c949ba69ed32d6fb8278f35951dcd33eeee59b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ebde8f9a52ea46aafe7d95ed8b39cfd601eb741b125355b2b004f72c6371f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c4802e227b67687e334c10df28fe86b93f21aae4aa23c35398b8179620c0de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b20ffda55deb602650fa4f5f879a7f3eaa13cbfaba800713565a9f90469ebd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0590b77a4961bec0a6db7054c338b8427d0a3818f82626d866ab5bf207100b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91853abfcff5a9fe960167e0d1adc5b71d38358f7e05dc80a2432b17f9325efc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c824336b7a5ad02862ca7c6db012e90a914c7f382f60113c35c292d7abdcf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfdcecb6183792125d3bb11bef47cffe0b02d462075ae52e109506ca46e67364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb43633c193154ae8dcc0dbd27b8595a1c7d2ca8e0d6c9db0165b3368041af42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0251468aca7a80d0574af3875c1dc44bf6b606d00d6408b374f57fc5c5680f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c474271276ea461c6714eb81c19c821ba00487df3bcb69cfd926ae84b70e20`.

The constructor preserves the symbol, offset and element type and stores the supplied element count.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.
