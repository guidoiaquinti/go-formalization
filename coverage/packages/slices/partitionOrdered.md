# Independent review of `slices.partitionOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Partition.lean) · [Comparison](../../../difftest/slices/partition/check.go)

Evidence SHA-256: `ad546770ec7f0e5ea91520e14a23171b0a73830e25700468ecaf2c2de46c4dfc`

## Independent review, 2026-11-28

The initial pivot relocation does not count as a crossing swap. The control rejects changing the already-partitioned flag on a pivot-only exchange. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `d81d66a54e415f498c896eaa505fd55b6b361d05eda1103a22aa34ed052a6cd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccefeb5dc911c5c8131b4b2a71f59f447c0a16c6d26dd114e3401d24c21a024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927b66c454b1c7724ff2254c5f939db986d0311001bba5bfa5d77f18e9f2455c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41115c5c31f11df40de686880bb1ca03f1dd3247aa255a32b3bd0d8fd7885023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b649ab97a6f572829dc07aa1f693ed4204f6c1564d7f28bd375147d14180a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7aa1dd1eba4d1ee7ec0a6d61f403e9775fb70e286db4c9fb95d4805c46a2f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b5e0aa8b46bd43968f00e51afcf67c3421424b35203467cb01978349da89c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f0038ac656e0d53d2b1109d362850a087b7c5c13e11910e04547ddde7fa519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab4124d0e394e3152fb49d1717977c10c878663b44e89e271e8f43fa057bbce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5861f4cfcef4fc5b5b4020e75cfdba15a1d91a9b854bb52030cc7bff8c3cd4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e9828db347dbeb2eb0aa19437107c196416724d266c81a7c3549da9f0ce7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4013a907ba3cb694fcfe6f06144e0879662529af7551043918a42317866f1673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e85af06b040a0be36d80a8f15b9e59f412f854424bed173dc3c4e66cc1158ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cebfa3890980b6acf44f630c53a83c122630b2a670b838e9efa24fc209cdcee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f7e00057c94cb5582477af3c842f047f8799036caca92ea635c58917fba9419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ebe52552f4fe9510471daca034781c153e43c3d3e21fc6b2c03f5a2f0a0b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea1fbad4fbd90bf28cced876c18a60ba9db06eeb9eb63614b831e8928b33530f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66cd3fc247024fc36f54eb25a902fab6532e7dbadaf2c50c5638a4b7b4560d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `befcef4f81d2e711bd63ce9668411e098ec7ea12ce29ab00bb81614eda890060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f84abb3a8443a9233ac603f226eb51872fd4dd1991a4f739c51e57b34f7a1149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b79551e8863d23b915c134f18461e12ec3d794b27b5e4ea7b7291e3a790ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c70dddf9c3f5b93a3a6c41961fd48068bfa6f348f96322b70be00421c75a020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d24568ba03b2e003b3fa371f40c982954508c7f5a3e7d31fc28116a6ae1fee30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e941658c28316b2bd9df24af9dd0ca92876423e5703c7d0d9488dbb58a18bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fe4479307d82b55740dec9eb9cf2f09ab40094a66f99f3ec2b62f6a0dee407f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f8ef0006e2e19e59ee4ba2b65d778a9431357098984c7a7dd1786859d893ca`.

I checked evidence commit `3ea0b44` against the private Go 1.27.0 source. Both helpers move the selected pivot to the front before comparing and scan inclusive remaining endpoints in left-then-right order. Ordinary partition places the pivot at the right stop after the scans cross and reports already partitioned precisely when it did no cross-swap. Equal partition keeps the pivot at the front, uses it as the first comparison operand on both scans, and returns the first index after the accepted group. That group is equal to the pivot when the pivot is minimal. A callback panic preserves the initial pivot move and completed cross-swaps and skips the pending writes.

I ran `go run ./difftest/slices/partition` and reproduced 6,482 boundaries per pair and 20,000 cases per pair for each seed 17, 2718 and 65537 on pinned native Go and compiled Lean. Six independent literal fixtures also passed with `go run ./difftest/slices/partition/review`. They detect counting pivot-only movement as a cross-swap, rolling back a completed cross-swap on a later panic, and reversing the first comparator operands in equal partition. The controls also cover a pivot above the minimum, duplicate pivot values, unchanged guards and no callback on a singleton. [Independent control](../../../difftest/slices/partition/review/main.go)

The scope covers valid int64 ranges with the pivot inside a nonempty interval and scripted, non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the claim.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
