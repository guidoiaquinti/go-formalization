# Independent review of `cmd/compile/internal/rttype.Cursor.WriteUint32`

**Verdict: FAITHFUL**

Evidence SHA-256: `39804df18fd42222ff84086c0de5ec3dfaf660771c7ccd243500704490cd611a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3b68127436bb77ba60a0979668127fdf96fcd049f42ee1ad0382de9e292e15ed`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af8166a293b6904ca7b5781a0d00ddca4851860c1c85c9bf94c347cd307b40d0`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `c6df588630a2f9d5cd31a8535258349a6a90b5da4776536aecb7b02c29c834db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d9f038b35fb2d4464ee06569e541587934ec1571a72e65b1be9f1aced8a36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038c79f458a843e4c1693cd921c87c6b3dabe942b543159e8699ba777cba4a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8eafddf70e7339fec9377842f287974247ef741d91fc3712ee837c4dc8d521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c51e0d40d40804405b1d01ba419a494456f3bf0ee61333ca46c2d6620ccccec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05f4fb45e1d86ce85ef6548099f7270b9d0ba38f90455e47654caee2fac4b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae1bfbf888dcf7a864438b5c8fd270a187affda00fb158468d39ab5b8d8cb2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48737e75c7de95ff478a64e90f0b93c6a4ba9dbef96917e1c9ce200823090339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5554957ea29d94ccc52fcfa1b52de2d24faea0c43862012d93e6b71f56360357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8006b3d0140b853439a872c0e5c11dc5056f97ad6125165a47b12950d1273044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50abfcdd6f69b072e608564bd0e0955e8895006aa226eadf2b8d2866ed908ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6829f183ea10de9e2a68c954519e0e00b28f6e8b6a1c771a8c173f904574c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `798bc45de83eddece530148a522915efe95de5499817f6caced809792265b531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d23a40231dc4ca29cde25c1610ec479ec2d58e824650297f25658abab915ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d7549dcafee097654d0f011ebf257692a3fb93abc78b5eb5d9688a1d73956e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e6e245227551d90de64beb1dd4afb4c85027cb2775c88341c510ebbe43b0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de6c2a4e1410a4e376f49dfec9eac091a039544537105b7a823e2590b41d9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a8ff1212c95842810570a29a25bc198eaaed5892eb10b8110cd425b7151465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45093c40aa9732586cb312f2ac7ad73806c2859a8f25fa5db3fa554c959e4aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8867b6e94456733ffdae52773beff90ea26ee36bcb16bf8117cb1db541a8670f`.

The aligned little-endian write grows the data and logical size to the end of a four-byte field, preserving a zero-filled prefix.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
