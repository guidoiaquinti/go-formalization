# Independent review of `cmd/compile/internal/ir.Ident.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The literal fixtures include ordinary nonnil symbols and nil. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `92873b25707f01b644367e651686c9a8e632695ff4cc5423f3efa35b5d2a4395`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4434ac13956d43bb905d57ffc43298544fb74214c040e4c6fab247a5677c9902`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `881385d913aa3ee79251bb064fbf1ce988b16deeff95b3a6eb9cab10c658c5ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70134ee43f9e757a1a1eaf8bfa8c9c8f19d0fc46cf91800d8b762c0c5494d3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38526dd56290fe4618bf6b924edef84ac70ec2748403449f63b39eb488c632e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3942e71f3ac3c2af7c9ad3ada538547ab5b6698ebc0246ba64517c3f4cab4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423ef633beab015616ec4520d22aa624fa74bd3f724cb52dbf044ad909d4c947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f85925af0e70ad93ac1dc861b631df8ae21979aa58056c4004e37b2649bb04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71c798b7d6b800fdfe474dca2173f1a6c103a834d3160960b1ce4ec06860c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5189da9d01870badc5cd67c1c906f196a3741ba3b5dcb094f1d95f35ce58bc5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d677fb1c3783ec746c198327ab48bfc4ba6e7948effb1c05505ac70fef62007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366a84e91318b448d230c6bfd07f7d45066f0fef7d4caa8d1d49e72cedf4fa37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d384066e5b3291acd441e0687f545871bc1b73b8a0d07232aa85ebb7a8d2464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f78dea6df088864796ee346a97505769d8887181febfe6061d43d04c3c443062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bcbd3079e0c14614cb870acefdb190ebf421eb7743253a2912b493524787df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265cb10b6f1c27914c66ff9fc46664203e7f53a5ad7f0106af204832a0b197ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9d8a5dac6a80c4db827db702410f1347330aa63b0b84bbf7931f112e4e70b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59435331e239c0f162e612f555c6a3d45d04c0ad3738db1bbbf1d5868377a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3423c8757cc928c1e324e2a5f23cbd05280ec0c30b8cffa8725d10eb0a3a2a99`.
