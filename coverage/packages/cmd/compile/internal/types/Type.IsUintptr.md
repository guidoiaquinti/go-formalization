# Independent review of `cmd/compile/internal/types.Type.IsUintptr`

**Verdict: FAITHFUL**

Evidence SHA-256: `1076d83a901cae0e737635e8cfa0b3921d38dd606f9bcfc6c2de86feeb215d9f`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `3079760f883a7c28e9f2a7338d44fdac924b597f474e0a77361964018c86238c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1865413669f96ea7c7c6042476455811046bb1cfbedb7756ffc544eab5ebe233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5397f0d739e97efdb9dee21147db2e7978d32a4a4e923b9acdda5b707cacc34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3b8bfb143da3cf6743e9fafc6edd9117f8957cfdf22f35d51a19038ed46ca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `695001e1819416bcb3197846c32b314325128e57b4e6b7684d3930b4b7937ed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d909bd7166c04e58f7e5f21b94139537a6e5674a38ca8083881eb9572c45a1fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `febcb085c3f0e6d2b3e7457e3d64b22c8628b15090544fca306db619d4c41e88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2744ee03ce0d716b9b942540292446dda1f603c555008a6e9aa775feb1c226fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18cde12bd68490aa48d7a8ae837d140b32967de21a9516ce6ae8b9547c4dc523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a218558ae219eac3a6de4b8acdc7b719a69a4da21272774f474185b7216d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7b8d21a792fc29ec0cd00dce15f8b0986ee0235ba7b3352a8488e18b9fc4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a42f3d9d2825a3c3c5d11e45247e55a7a028051cbe408027c5fcc414ecef73c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64bfdb98341ca7fb8bb1263d61a15b6634e142b8ff63c9c633955eb06281aac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d9f888ac98c0104d34dbad747d79bb9b7277e63f8472933937b788dbb00045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3e60ea73eee789f45853ed903acb56f9e64c6e3c091716b495d70a3228ef99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2756159fc4e25fcc70c2b463ef1b14b645cc2154f35b1237c49a27458c34cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b92fa5786b8b312411e74ae2bc73c325672e4030bd6812bc3b21cbc8242bb296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07cc05795f8865d27050faa53181d8be19223f58d6925f230d9140246294349b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61484e8fd5d5b659b5ab6bbe2bb2963caf40c461f8924ecf2357f50bde2a3e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed285b8dd9c2c775a21416d1b8b769899f92de40146ed5ba825197d54c43d149`.

The control distinguishes uintptr from uint, whose other integer and scalar predicates are the same.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
