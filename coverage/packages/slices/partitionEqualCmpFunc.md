# Independent review of `slices.partitionEqualCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Partition.lean) · [Comparison](../../../difftest/slices/partition/check.go)

Evidence SHA-256: `0fee767340f8d7bbb3f7c88ca4b63783a01dd9908f1475486ca0c2e90116c697`

## Independent review, 2026-11-28

The source compares with the pivot in the first operand position. The controlled trace detects reversal of that pair and checks the first index after the accepted group. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `d5063997e2d0b592ab2065e871474378d6e3f5f0d7a20eae3641605f86f92f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb255da6fa95b5345596f75dc25221bd4c2a5db264acb4daf05b38270e9a9c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d21866c13848da31bf9b64f402a23d7271c6ca0d9129653fc87322c2b707311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7281dd39f89eebe766685c27d96ca27ba879fa43caef2717410957398b37fc30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288826faead75bb11d6d7c9c15dc9dbb9c81315cf45bbfc6d31156ec93a2a80d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `179930d183239c0215323390fb6bd280c28aeba3f716d026ff106bbf841bf6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2dc906ba884878688deec4155ea439b1dab121be366fd75c04d421a41b7086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a74d88f517bc98c1d4887556a034a5a8dfbe11e2006f9e298102cd592ab45ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7179167ac6edffe4fc1fee5a1acefa1ec15ffc7e37ad4c729367eb17d0f0e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5d0cf11a5298896751ec43b28dbde1b4ea884129d958131aeb7ff5e3d4969b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0345351072bb6bd47591b104c1a0eae6d5c3e0071fd9490b718b1766c34791f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6659fc6601cc2baba1ceebc069cc7adcd3e9fa2d921b159403d83cca0524efe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0fc56e54dbf5eb7304a42792241fbc8246f8c5be17cc0ed7a2a0359b526d36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `949a9daa9cd9b5c5d9d666d373d31d55d28942654cbb32aeacdef729d8d33c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d3066bd181d227d1619334bdbcfab359bf9ec753e38c7097302ca26d0c6522`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0d1bd04623dddc1279488ea17e7c410b85e8d45e54190a7ac1b623ee3c1802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f09b7d076fa59430b940cdac5119d99272a4c0112ca13d38a0873552d516d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02d5d2d18e4a3152c2c782ef1075cd0490cef2b4d36e7ece5ab26db48313ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda476e56909fbc7fba0661f23c50c28a61de1518b53b439a8b00cba066962ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a80f0ba2c77c469b228c4176b5ad671a88d8d25c43ce16fd8fae4b7e68f3873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c2b24eb0d07ee3879b5e47ef5d3bfe3004ac99bd4e7b330389b16f11976dcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b5aa5ee8d7ab1bc34fde69390852c3a1798f23d050db74ae8cb9f465d41431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b0f08c3afa839c78db17cb9c5c83cf2f976d0c5f9e2bf5884dc36c83012e9ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077a1c1ff2f4d24da4634b098f9381b53be5d2fe7cdece456eb77b5f914181e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3856726b2a67c3bb44f6106a4d1bc38efba4dda72f41df89d83eeb164ec6e39a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6712f55158a00a8873323e3ed47bd5d2142ecc9264c1370b803a9b0e4fdde556`.

I checked evidence commit `3ea0b44` against the private Go 1.27.0 source. Both helpers move the selected pivot to the front before comparing and scan inclusive remaining endpoints in left-then-right order. Ordinary partition places the pivot at the right stop after the scans cross and reports already partitioned precisely when it did no cross-swap. Equal partition keeps the pivot at the front, uses it as the first comparison operand on both scans, and returns the first index after the accepted group. That group is equal to the pivot when the pivot is minimal. A callback panic preserves the initial pivot move and completed cross-swaps and skips the pending writes.

I ran `go run ./difftest/slices/partition` and reproduced 6,482 boundaries per pair and 20,000 cases per pair for each seed 17, 2718 and 65537 on pinned native Go and compiled Lean. Six independent literal fixtures also passed with `go run ./difftest/slices/partition/review`. They detect counting pivot-only movement as a cross-swap, rolling back a completed cross-swap on a later panic, and reversing the first comparator operands in equal partition. The controls also cover a pivot above the minimum, duplicate pivot values, unchanged guards and no callback on a singleton. [Independent control](../../../difftest/slices/partition/review/main.go)

The scope covers valid int64 ranges with the pivot inside a nonempty interval and scripted, non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the claim.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
