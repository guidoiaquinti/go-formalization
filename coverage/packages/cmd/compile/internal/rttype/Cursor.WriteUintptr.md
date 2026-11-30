# Independent review of `cmd/compile/internal/rttype.Cursor.WriteUintptr`

**Verdict: FAITHFUL**

Evidence SHA-256: `bc743aa80d4a3d01c9d2066bd6655673d627a342142a8ad3e29615084077fbf2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ae1b38f1b62bf4944e26cb7b4b4dfb0c0ba8dda340ab5f425dbb2e0b082c324`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ba88cbd4ada267f13a70775a586a6b5160b17a1ce6c528d545f2ad233f1ffd1`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `a1e1c2d6e3b43a9841d5b08b5a5c91b60b52ca7fb20e746fa9d2a4a1ff1384b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08bb03901bec871b787c93152356115769ed1cfbefc6f35bcb8ecfcc8969ea3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a5411a7df3f856b524aa8ca966d895bb6d4742c04252650f6a7058339dcfc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd578e309148bf1171b4208f692a8b543a5232e99a7cbcd23dce88014d4f32cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff4fcecf3954cb782fda4b42702ed521b55a711c7289bbde8d39e12e35d8a87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13c3058118b6c8933aa55d4b440a47c299e605896891fa634af3f4be9d620acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fee692826f3656023e20740ee808bad2dc1c45f7918ab2e452fe889afc1e65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0071a9f2672c4271b2f1e9d3955fe46924b9b32d7966189f8af7e62616991fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e34fe10a1aefd588e1a9993c827de9b2b0d905123fb8ca9417ee2fc09bfa3991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ca4a01f215b2248321e42a336d0c40e77ad2b12f6cb1c202b63cfc6178882c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d9e4e1ec390b72d815a46121fa5caba9db2acd52091d117bf4f476338720a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bff101df5f6c1f49038d61bbce523b2a71e55ef4dced10d4c66c193fcd0ef82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1db0388b77ebd62c6aaae678198f648471fcbe86f84ceebdce52949dab115d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a058df768892b69922d8ee2a6fd557521a41a8726913487d5f0857b8f0145c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c358fea9eb540efb94dd680920fd5ed53d67199d3f11a7152b6f89ac96f4c87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfe7a2baa0fb83954e6632ed5e7da8c3392e78cfc6f8b92e37b896064787de0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1917c8703ef17d70d2923e65573ed8d6c2aea42a4f20a67a6b12034c43606d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02124b8607b56eed4187135fa04ed77b1cd2d746d80931556d6a00b09e7b994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea014466b36c47b74a80e22ac8c2aaecc6c9ebd4d5772d845a7f890e6681a142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08481220fd906379bb07084de8873fd32be9f508fb73429710a610567202caa2`.

Four- and eight-byte profiles distinguish truncation to the low 32 bits from preservation of all 64 bits.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
