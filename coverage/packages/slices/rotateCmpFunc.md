# Independent review of `slices.rotateCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/RotateRange.lean) · [Comparison](../../../difftest/slices/rotate-range/check.go)

Evidence SHA-256: `fd6797bdd9d42093f24296e3064a9f9ec8eb6b671e8dce839a917e85058c67a0`

## Independent review, 2026-11-28

The comparator implementation has the same block-swap operations, with no comparator call. The control and direct pinned comparison observe the selected backing window and untouched cells. There are 1,124 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e542a37c4e5c5c1a26c7de862982f00e07dd9a151b0b64c3a7044050b28abba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626708e82276f4adae89e72aca67d5e00a3039ba7f603d44c872353b67a13996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd2251ecfd75188fdcbabccabf9cc179f427c907d3afaba474d74d1001330e7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a85022224020c0f24cc037810381ffb24cc0c6d6989f536a7eaff933d8ce942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb22baa6c128b51fcce5e6f85744a67e9a99ca82b498b798e5a3d1ce0a06146f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0619a7b055d25f73c36e34bd341be67d96a1d9bb4934be9c973caf9f8914f58d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b51f3c6e3b12b6e18af524fd4358cf76e7ba3b07033f9d8ee66d36bc1d4b86d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b915065db999ba20ddb3fb8b1008ad69280005b0521fea9997c797da7c1f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721139a89d7b61b8fe4345d836e6e537e4e53c97a786eeca0a074f514a598799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d5350ff00a06bf5343a4e8f2fb90e373b80ceb53ad4d67a5097d9f2e3ee86a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095f262e377821caf86d84fe16e1aa6e3571ba6c0164bcb196e1b289ad8ce5bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db4d1f88d6fb3ee3dbd5fbd92f6efaccfe08039b9978db87539ffc147d4a77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3c57863d4e947a4a20f8ab4a1394973fe36d0807132c1108f77b300503fbfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3830f11e3a9170b74f533029fc8e8a2b85359c4e70d8109c9ec0a2a8c6e60ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c3632a4f7328315777ef2da1894fea62c7d5d7590775bffe2e03db612a961f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7caa7a03b56d89363e0aa900c68884e8983236b606d91e1b7786d33dd61303e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9c273b31c628d59765fc37dd474f951e40d187a5fc5680a1a9d7ca52d77c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10a68b9e54678558e460e03d9d23a6931a62e35e8c4a67168baa7ccce6950db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7bf45cf7fb108ff55591eb9f3f211ca1c23ec1b53760125824448a83218f9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0f8442c57747f45f664b4c1ff0e5bd2be20e0a44dae8af9f24210b8d4ce5ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0846aad3c2b1b2db24bc9b96f7cc7f776400495026f23038dbc5abc9c26dcc7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cd205e2c51aa91c5297892183730c310a322ed13ec2e13a53a7ea124b64dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77fed91aee4163d35f8103990e0ff3a8e85c69a814c4c4a5d7426251ef2f4e25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cadadad842519560f9d12cc83a903c82238ae869af059e05396c1cc02c31f001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe20bd9b35a7521a40f745c10d54e1ac4bb2c09458979d91073ed15e57aa1be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0f7093dc078aae0eb7e847d9780bacc6d57edeabc0fc9690f7cd373e1d82e38`.

I reviewed evidence commit `e596c81` against the private Go 1.27.0 loops. The model starts with lengths `m-a` and `b-m`, swaps the same front or back block at each branch, and uses the same final swap at equal widths. With both blocks positive, each unequal step strictly decreases their sum while keeping both widths positive. No active block extends beyond the original range. The Lean fuel suffices on that domain. Both empty blocks cause a zero-count swap. The comparator variant passes its comparator through to the pinned swap helper, whose body never calls it.

I ran `go run ./difftest/slices/rotate-range` and reproduced 1,124 boundaries and 20,000 per seed 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. My separate `go run ./difftest/slices/rotate-range/review` passed seven literal fixtures per helper and rejected two block-swap mutations. Omitting the final swap leaves `[90,1,2,3,4,91,99]` in the equal-width witness where the required backing is `[90,3,4,1,2,91,99]`. Swapping against the start of a longer right block leaves `[90,1,2,3,4,5,91,99]` where the required result is `[90,2,3,4,5,1,91,99]`. The fixtures also cover longer left blocks, both-empty interior ranges, nil and nonnil empty slices, spare backing, and a panic-on-call comparator. [Independent control](../../../difftest/slices/rotate-range/review/main.go)

The evidence covers adjacent nonempty blocks and the both-empty case, with native comparisons instantiated at `int`. Exactly one empty block and invalid signed ranges are outside the claim. Lean proves a general both-empty result, comparator independence and equivalence of the wrappers, and a concrete unequal witness. The general block-order correspondence is checked by source inspection and sampled differential tests.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
