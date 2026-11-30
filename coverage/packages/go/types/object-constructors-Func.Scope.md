# Independent review of `go/types.Func.Scope`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c817cc38e1e2bb8968ecd99d500a7039829a0c91288bf0098bdbd3675a0c52f`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `a14125c28d8780f5b34bfbc5a07cb0ed57e3d3a4f4badc24ededee909b8ecf81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `798862788136deb75317af51b4f977a98cc39488f8fcae0ce401389ed52c5457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642e706f6e71462037b2492b040428b242c51f638efa0e126db1604d95d01fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a77c74903c53dea81ce91bb9f04b51799d5cd8dc7c52bdfd42cdd15ae634d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46818a5153cbc3579aca3aa45d125211c0a7b0763806b23d92cefab9352916f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f77137056f26dbf28d540d9551b8413f87586344ca89904dffc2dd8698eebf8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1b75703da880061aacce78c6fbbadbe46d24e1f273810acb4c6f73e3db89d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37d15ac8edaf50f934ba849102c128b1c113d3805a873888802124345d7f20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b20a030ced4c66979b1fc6c7b39d90128dbb210d9364e8a3caf64b90ba672a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af419a5eebc216d5b23912250609ba52be74c57cd7c1cf45c9e0cf0f8b3c485f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c37b56a0c06d526216e21c05f34e94b8eac9f8596e3e61b206b032fc7bacd934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f311651425f7d49ffc7ddd4fd226b4584a63e74b2af184f8df73ac28722a9aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e7855a4539a8f9229cd8c46df2305e3be380a8ea66e30402e1affe083f168c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1784c963a753e3c63db1c3004668ea4de24e36da195dc811e4f7b3679012df8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abfbd00fe3f3d78248476130ddd8eb264f00f8e0d8f621aa809da18c62542b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08abb41fe8b52d5b8976d882cf1f41c2274a3246b8cdcb647dcd9afdfd7780df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b35800371cfa2de5bded8a0bef3265b795f225907a0262972a15753bea7b342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890912b78d8efe03aa6959a82fbc4b6f044898b9c3ba25f7626fa1ecebc99083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8288998b78b664f9e47f743a6f4e36963fcd10a417953bd68f2c8f9159841259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9a7375cd69b067ea1ea4fa4591edcb1adc7e57dc3f0ffc5145af55bfa0f9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e498f819e180afb0a2306f0733a84c51f471f212c109c1508dcc9983eb0af7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df09eb025cba216d0de755d9d15cd9e0fe7ca4aea56f57dfeae3ff8b3df32934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c2d01e671a5ae42687f712bdc2061cd61876385c4870d1e48cd18ffc4102c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa98d6c7cd0a4b8861da0b9da2f44601d557084239eda0a563b475c6897b3c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0d811429b03c312ae3edf518925bf0cf006f324a35843454f20146dcde7d187`.

A live signature yields its exact scope, including nil. The modeled error denotes a generic panic, with pinned checks for absent type, typed nil, wrong dynamic type and nil receiver.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 5 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
