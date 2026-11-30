# Independent review of `cmd/compile/internal/rttype.Cursor.WriteInt32`

**Verdict: FAITHFUL**

Evidence SHA-256: `891b6ce2c283d5943924dc8146b4a02cc665e75edb30835e9a42c5a839df46c3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06269037e4f571ac58ebb75e2edd20ea5455236b2b9bbd77b200f8a654d0c10f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f56ea6bdd178ac600e7892ca4824f1c35290d6b33f979c90d91a88261a6e08c`.

I independently replayed 2,016 fixed cases and 420,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `b406febadc271ea7d1d8793fd8ef8397152c289b126acac8ae5ffc59aee312d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94ad46f2365c04f9015cb9e04ef4fd3a921c405e919d85923484e8ce1e10cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1f91e3f5b43d3de3031396e66a97dd3571287e7a54c2f875da51c9b11f3114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf545882e65ff043b9c162b861f8ce9fe5ecb6d55fea7a391e57494501e426b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da629c34b43e11bb51b9b1a4946b53a4ab094c83393ce6af5a45bf6e3f73b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07cc1a1f47d21fe299e2ac1d086badc3f0a63928fc0b9b372d7c355e1bc40b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a9b4fabb4562324ad497bd9ccfce3ba3b6fc51908bccbcddc0082c9b71a7219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed4322a98277ef77bda946fccef15e938e912ebb88ccf8441fbf445fb90a498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c24ddd25239787dd11ea770900b9e1259a9f4201d5e8c088b192e27abe375d78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b67f9969889c7a1c1c31abccfb43e2ec25840414f17cab68e2101a99e92ba0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75d375da46a1d0f02d92b2e5dab191832c0cc0539c41acd3fd7bf623da32f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a44b780c8796f60a280d715acc4d656e27db867ab5e9f37573371d6d4beeae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1aad7b4f4c5403bfd824566bb3790a487e6677f5264010fd8010b931715541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1b191b673d5dea36311f9b71ede5280cf790428e81cd5b75cb4518ace7341fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5d9c4a8abb2104d74fe626004271c57bc14854b6b218691bfa364eea0f0be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a893db3135b39682e7729e5e06ff95b04e91fed5d4b7869333dc7f5a080449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9368aab5fa2699a8ca283f0a4b09c4f77c8f169e4931da81033d00507cae302a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91124fc5dc3990e846b0d50383f1eddffab8ea662d477c0d7263b883f4482929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d42e79d1b7e02e9112b9ad454ae54c2b43fafb98c57220873f2a582911ff906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `816e26ebffd1e6a8aa11ca8cb8f1d5a19dce06f9eb98508d2379243fe336d26e`.

The big-endian representation of -2 is ff ff ff fe. The check separates signed bits from an unsigned magnitude representation.

I inspected Go 1.27.0's pinned cursor, scalar writer and symbol-data paths in `rttype.go`, `objw.go` and `data.go`. I replayed `go run ./difftest/cmd/compile/runtime-cursor-scalar` on darwin/arm64. Native Go, the binary encoding oracle and Lean agreed on 288 fixed and 60,000 sampled rows per declaration, using seeds 17, 2718 and 65537 and both configured byte orders and pointer widths. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor-scalar/review` checks ten independent literal observations and rejects eight output mutants across the batch. The evidence covers aligned kind-matched fixed-width data writes, original bytes and logical size. Relocations, machine code, symbol flags and allocation capacity are outside scope.
