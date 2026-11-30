# Independent review of `cmd/compile/internal/logopt.byPos.Swap`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. A nonadjacent swap interchanges exactly two stored diagnostic identities. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `a2bc02a0330811ec86748f8e64308a48469201297d97295fea47c83561b22beb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `28b60b0db9bffbad5ac693589a34b07759537e7cf91e8c0a7d88bbd7314f50e2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eec4a0b27d2d3ea30d3b074f1f2305b95b22bb424bfe2c8ef1da00ea992d0cb2`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `c64575edd0729604c46179aa49dd57c20eaf56619a57b5974f748160613fbe8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3fef3bc5741009d5f4784b2c8f4db695c047011fa1131f61aa6fe109b3241a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4e5b8eaba0bd528dab5a67a851c89615e35c530359824774ca1327e1fad811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6d8b51c8ced18eb9b9c83c1a8f9f6b69351432303a9c9d749656a2254c053c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1237f16e43e8f76f79ef82063f7c1913d915e0ab228cdc9defe71f47ce6c468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c843a8f0f1e372c07885e9e54f3f9e796a4e4e04222b31ad04c5092ba854e452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d32df15146a289ce5b8a9242ceadbd72d8862a5c0c48cca86a7dfd1063e6f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c10fb44e7c42d16d6547ed58e5df15d77fd6e665145d02f8c5e05c00993121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a836502d39804dfca1341137679e6f3903512ccbf7faec86508d49e9d6dfc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52dad779f0ed22920fb06874a916952d39cd9097cea6b86b9f5c85826ec79149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73517d0c3bd8dc05013756a1dd7ac91d9937dcd0a4659382b2b439e595bee65b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4d55261cd69f5d927192d3282ef452f6d73c321ed3dc49cd8a64d2d5ad16b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d82f66497369a9ac7afce86a1e71e4c6c18c1de04023546d71f58de224b44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c48c09b3269f73e805f0acc2194d50ad9f87e4cfa9865196a130ec78400f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac571e9c2fd9c5ccdc2442b7488fc05be630e26d612c97cd57bc9ebd1333395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2c38040bc81f8b186f30e299c5fb14b3d17eb4fed51982a1bb788163325c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc200ae4c8d13e3594b45f527353762663e2f0302cfd9a1f74148542f05a9c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84f8bd4992161e44721140f25c1730ed0fcbf61009c790e256d4a22f856e7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cee7dbc99c9ae6e2326f14f6cf7bfbd68f8cced7202f1e822a93cb26c83e301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3642b3d6511ce7bad5ed136949e6b81788f2aaacedd795891a85de2e7b65a11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b66002e85e703c49971c015b70c4fee553ac540f4b97e9ab346fb62e55840c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04bb47e5cfa1da5c35455dc7a0fed59527012aafd2eb617d2a8be7dce6ea558`.
