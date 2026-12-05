# Independent review of `slices.isNaN`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/SortPrimitives.lean) · [Comparison](../../../difftest/slices/sort-primitives/check.go)

Evidence SHA-256: `b4910dd2cc5840fe2b9e15e0e93012b6584b71d2e6466ab0994cefb1626caa27`

## Independent review, 2026-11-28

The source uses non-reflexive equality for ordered values. The pinned float and nonfloat instantiations match IEEE classification. An infinity fixture rejects checking only the exponent. The shared driver checks 35,526 boundary rows and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `77eada51280de8868b457126ef0081e355191b75e215f96a467c4bbc0c3d0c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9bafd1456f8f8897f01d440b7768eb6e34813a703f33819fd6bd750e7bd12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1050ed511323788129a32b9a7518f3004f467331f4d40227bb122d6fffb2542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6d5ad0c8c93e709533b9f2677e5a660062520d15e9344e91338dbc250d2e1df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96de0afe326f83e271b73fe122b9b25dab87a85959918adaa715bae0a9c6a82a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bb63ab63cedecea150020f9d36ba0d3071f27fb5454827c40a5ad6eb8050357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e64144b084c2a6ac83ed1f6c087874908dc778f04ffb2cf188d5d62cb7f621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48277213633ed16c44c3c2005e30171c002ba7596b754b8984cb38ace0ebdd5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21964fcce3d541b670acb3bc5d6f93b24cb3e7231476d06260933aa5c95a7af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51bd59d4f55706ebaf03ff51c45caa1d0b7982042dc05b75f0ee84f23a120111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b9cc74291027ab9c7570c57f93728b1ec38babb86c7e02233d9826a3ba16188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654acd24f5efbcb15f91c067209ea7329a1f9bcbc4a3f05f88026e71f055086a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcea4d2a23c1c329d5366fab062b25a22b63b6634b0cc77fa35829b850c234ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968fe92b8cc0d2d3aa4c45bd2772b8ed2d645da6ef477a256fd77e903b4ffe97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67968fd2fa29880c62e287dddd4b65dc73c981367100b5ab97b2461785afad6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cabffcba0f3b34f4bb98d8c8a5c7eb4f1124bc26c173136aef8c42adbd31261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087555e93644b2a2d0d5a642ab5e9442a2dfedf23e19ca70753803b5069f9f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d00651db48c7a93c09d930709faa78da77e9606914f5b74c3d308aac69b8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec4502a7cfba515010b0d0260062b57d6c7fea2bd004ad1be493937de3331f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eccb96e363259effb8ebb44f7efd13b540556429f5ed7469c6721e6888d35c23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `377099a08a5f5df6704fc7d15c8bfdf027a4ebb5943fb20281a2d5d8b32e7e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa4fcc6a82ae91680fb8a4b6f1a45a1957b70fbea4cc391e47ae7df4eb0f12b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c149e8bae74afb25676fdaf29de24af362260ba91ba936e4b7a6b811b00169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797ecf3971b17568ec4090a0c8bbbda28efff42e3e0c6bebe048ff5aeed63d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a41e7c09f2e2def6a8719ac378624e837bbb451b019bbb01573ae537382839e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f58e8011f88e5ca69b2c64e06440be31832ea1c78d532b8d0a0064de438992c`.

I checked evidence commit `f15e6f3` against pinned Go 1.27.0. The generic helper uses self-inequality. The Lean exponent and payload rule gives that result for binary32 and binary64, including signaling NaNs and both signs. A zero payload with all exponent bits set describes infinity and yields false. Ordered integer and string values are reflexive and receive the false branch in the model.

I ran `go run ./difftest/slices/sort-primitives` on darwin/arm64 and replayed 35,526 boundaries and 20,000 per seed 17, 2718, and 65537 against pinned private Go and compiled Lean. Eight literal fixtures passed both through `go run ./difftest/slices/sort-primitives/review`. Treating an all-ones exponent as sufficient misclassifies positive binary64 infinity. The fixed control also includes negative binary32 infinity, positive binary32 signaling NaN, and negative binary64 signaling NaN. The native overlay instantiates the helper at named float32, float64, int64, and string types. [Independent control](../../../difftest/slices/sort-primitives/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
