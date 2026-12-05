# Independent review of `slices.partitionEqualOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Partition.lean) · [Comparison](../../../difftest/slices/partition/check.go)

Evidence SHA-256: `aabbcf3cf8f34cb6ba8084337473ee95a04ea6134515cba9accd339bc0e43403`

## Independent review, 2026-11-28

The source accepts values no greater than the pivot and returns the endpoint of that group. Its caller ordinarily establishes that the pivot is minimum. The reviewer control supplies a lower value and rejects accepting only values equal to the pivot. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `064ca364ed25651e564fae2fabd615faf9573715b94a380c6db36729cc2a3289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3614ec71877575eb350dc82be66371123f9cbd3e69222ff9101475f984d14e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `725cdc11e5b3e242381046355748040c1e2639d7797bf4098356e4d9a2a0c20d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4f4e1cf7a283384c8b8de2fc10404c4095d2d5aeb6c94024e9db368901823b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f25bc1922ac11db65c36f2c3c044e856a1cbf6b5d39e662f780365db8a93ac37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef12061e30a3cc0680745088a057e96a26f7a3c4cd87d6630fcae7f1b7d8ed6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed2b91264503415b6232402534cdbf4d59796399e19f0ec0950215d6145f825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6b6c8802481da8b6d84a5e356b985502f7fcc2213f17bb65d4c5b45c4ec019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55fe29a92f8f1dfa88b4a6aca54f16f5ce036d70ae2a8f25a51f7e8577dcd417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea5237a351441c2b3785dac5430c82ab6407eaa52ce7f619ec0652137a71419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c7d6e6edec83c12fb2d951a59be3d8e6a983b6ac0ab938842a5e234a8dc779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58225e42e6800184741667364a7173185c198fb64e30963292dc9197dd3958ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a76ad18d72943ca71cf98e4ef8409c5ebe80e91cab62708c20defbe334c52bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c0a9651fd1e13157e1b3790ee37f738f6788bf9860d22c148b6a187468e7eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80d1be2483fa903559b01fbb32af78360ec6777e8d47fdfff4c2c6df9c9186e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0925463dcf13653ef37a4d54a7b817bffbfb3ec73865e914ad8b8eabb5b70f04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac58e4584b8dda91d75e624d388118a4178e027ba6a0d64b92de614b107bda1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92c7fba228c293171e24580728e5dd0ad296cfd87bf7ebd0e62bc58ec0b1c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb0c37d0c7a81780d240a6d9c4f10985a1298bf168c58bb206ba605ac3b0586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `128c84c74e89875cf802d6e823ebad0ac1c799032adf8fedba7a0e46ae86e729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff1352eb118e9148c297438acafc90076f4dd1602cf6e824ae9c25dc002d3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f210ce96eb207464bd54f39dca6e67dc3f3acf07adf0ab256ad52a05a7a7f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a9af33fd452f3d37cab38c88d639adf7ef2f0fdc5c4e34c9c86d40098c406c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ccebbff019e4ebd826b36c9fc929fe15a57d202be356043cee6592d8a35ac73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7307cf86ed945336c20893add5d8e288f12ef8f88f4bbf991420a5ea9424d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf6435d15b28260b8c1ceb1f78b62a739ca0793560b4275e9060ac8d6181147`.

I checked evidence commit `3ea0b44` against the private Go 1.27.0 source. Both helpers move the selected pivot to the front before comparing and scan inclusive remaining endpoints in left-then-right order. Ordinary partition places the pivot at the right stop after the scans cross and reports already partitioned precisely when it did no cross-swap. Equal partition keeps the pivot at the front, uses it as the first comparison operand on both scans, and returns the first index after the accepted group. That group is equal to the pivot when the pivot is minimal. A callback panic preserves the initial pivot move and completed cross-swaps and skips the pending writes.

I ran `go run ./difftest/slices/partition` and reproduced 6,482 boundaries per pair and 20,000 cases per pair for each seed 17, 2718 and 65537 on pinned native Go and compiled Lean. Six independent literal fixtures also passed with `go run ./difftest/slices/partition/review`. They detect counting pivot-only movement as a cross-swap, rolling back a completed cross-swap on a later panic, and reversing the first comparator operands in equal partition. The controls also cover a pivot above the minimum, duplicate pivot values, unchanged guards and no callback on a singleton. [Independent control](../../../difftest/slices/partition/review/main.go)

The scope covers valid int64 ranges with the pivot inside a nonempty interval and scripted, non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the claim.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
