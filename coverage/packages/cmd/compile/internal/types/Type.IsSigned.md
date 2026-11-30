# Independent review of `cmd/compile/internal/types.Type.IsSigned`

**Verdict: FAITHFUL**

Evidence SHA-256: `8730820bc0e2f596ca59e138f763375cd7b5d9fb063f5179965c1142de740511`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `564d7eeb1f173d58ab183fb4f414d4d34bb5933f10acd02a8cbbe728d4a88d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `006393ae3cd82106d6cec728cf56405b20b4bec7de3f0f8c90e376d119fb9d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e40d9beab4852ad77a36cba30d8bbd2bfcb83c81f5aa37b1e46f952cd1cdd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f43160b2021a2ec35f971fbe63056689ce5d80a6c9bc32cdfe6806d12a0a694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acd128eec338d364775bf824c8571d0d788aeb3e4cedd3473015306cda131dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7913c38dd13c78912b6a4c3acf82197cf98424ffaa43584b21f71030ff5c987c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `920c1fd30c137eaa6790ea944710483a488e1ae4fe4db89a30c39a7e783bd6ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a2eb7a02fc32f1d31114629dbb60a51822fa614bf83a2f962f465b729fdf47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed6440e0c58dc140bdad4792136ca3184eb66b15bb2c74d9a08856e3e0e4e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791fb6592eb175bd5d39bbac9a852849a1a0e33caa6ea3b166d944bb2182c689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3cebf0be404db14ad30879ddd821fd6e0e3a4204b566638c070d02b2ca77d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f289efcc1f3e7b1c86367b41d2f582fad98d75392c1487903b734b1f2f89a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d0ce36be3deab3e768012884869fe6ce51cb8a20e79f52d5645b2075415e50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c9c268befa889b0d95f2560bd12ef52fac3934435f80427bafa55fb3d68cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d681665f5d702a508670f692139d043d5bbec7a6f5632dcbdbc4b9b3626058e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54573fb722521455c3d0278fdb162f4e2da27fc921633975b4e5d7b666007bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f14c8ad9d70b7f43b225a586bef09f6de2ef8c8fa5a131df25605f0099e70712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97f83fefced7f67424828d719ff1ef57f6c4eb708648c842dfc1f28dd8023ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf736431a66c53a1af95dc9231da6dd305d585ff0e313686064f444144d78cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac87214c2c43a5c301272ea15ffaea30583303c44fdb1c95fab452ec6c062f6b`.

Signed integer kinds qualify and their unsigned counterparts do not. The fixture uses int8 and uint8.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
