# Independent review of `go/types.object.Pkg`

**Verdict: FAITHFUL**

Evidence SHA-256: `fddc6a12732851988d16a5768676ac4da219aec32f3d540a166b497699cb858b`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `52a6cfc7c8f9f63e0c25411ea762e7add69478d278e2b346adea54760130daeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b49695c09b3a65ba8b10f32e1531566cfd5b9977f460b28fc4d648a4fd8ce8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eb299b71cd298f4bd28b155261fe8edf33d01b2b8acc35c307094bca321235a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93127ba79a5002f8d4e6a29ff33670ed4cec30bcd8f4956a801a0e418969b21c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7b6d3eef2dbfb378e17f8d8f00376d27fd1a956dc7bb523d51c997e7b56a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96cb4f1d3c992861918d0a1cb32bed3574637d36f0d96844ad22ff87648886db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e8f2e8b30c179e2ea4397a059ab0e2323f526f0766e3cc28aa4b06619bda891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0497c848be1a836556af99380945c6c6f443844e9635b52c224831c431d9242d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c87deba9807d17751f2fcf6b492e499a16af0ee157844f8a6aa195a528210ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05287f903fc44a5801b8be747ee38165111742ea503d9ec13419fd800fc83d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e534dd821f84e141c0b1fa1681c14614055df448db6e63a6e73dccba0e4a7d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a74961cab3d24bf1aa7a5afbe3488705eb6d6915dafab2c93bc746e2c4f9f20c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e8cac7fe0906d02ad0233c10267cd89966c77c6cf797408d1c2d574a19a8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb82c44e02fa01ac8936b29f4ca5a4c68350bb424b95f683a31e42c53a75fde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dea0e101a678dd37f4ed68f093ee1518740279a522cb365f37dcec65337bc76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4ca091d1917ae1f344d5b9a8070df4b8c4b5f78dd68c0d8bad90be381da98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8caa6b34b58acf352cc13a3232c722e54df7264e00b8b73cfcae725359c7149a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6f977e8d856129808e10d214b1053d6f60cbd3948c50dd2eb679a4db291838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7df3849beb8e0225e324944377ac145587c76f8da18c044ca38690c1591aaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb1c3e096818691beeb32e6ff262a47fdf5a14983cfff79a8684e0e2c47ab76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `182d558138d46fd0d7a72f2770a06b316d393e8adecf53fbdb01027638691a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46ccea2484bf4c79b87b52673e66941b67b78c0679b5ef89a4a4685843a9b3a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `667c0a5081ab105074fe611d7b476860942f685e0ba8270abd70e1b1b70d0ebb`.

Distinct package pointers with identical text distinguish exact ownership from string equality.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
