# Independent review of `slices.partitionCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Partition.lean) · [Comparison](../../../difftest/slices/partition/check.go)

Evidence SHA-256: `387d921af4874971bf5747a8208ffd8a4e4ec9347fc49dc0d24c39e4703ad60b`

## Independent review, 2026-11-28

The source compares against the pivot, exchanges scan stops, and preserves those writes on a later comparator fault. The control rejects rolling back the crossing exchange. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `70d05a52ca483cb75742f2bda92f7bd92300b5e407e702674ab8d44a770a959e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1766c9027bbb363afbea42835a3191c10029c05394fd1d31b65e26f69a22c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bc4caee507114cb759fb7c960feee763ebcb850c25f01e33229baa881cb54e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8a0b8e6b994c380b69161924c09d8bdf07b8ba156bcc3c90c86718d3f4ccab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8060a87d74fddca5c3b4f4bbce1e5e83fcf3fdabb3be970bdb629e671a717a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3ce8f8ccca97b75bd86d7c29d49ba4e51166a392cbe1b5fee0a34dc3059515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd662f03ae94821018b1ebf1641d73d4f49aac969d994002257034acf2bb49ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554bf96ef3ce957f3605f3071cf8dedb86403d392d2faa664f0d6268a249cab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `762ab46205311ae226978b3f4f6f8cf97474a85dae34b3bbdadfe26166ee918f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84cdac89452929784a2abd47eb8e8b4a3e24533f29ca7578ae6dddaef333e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `852cfd1d02bedef5dfdf30ceb95e93a9ac7851ff715841f4cbfaaf02ec73ea9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288476d480549aabae6481ccd7d8d5502977f7a16912b0c068851a830a6ebbcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48892a300ce3c0614c34101ffd4f480baea5d712f8ed1200d3852995d6eae5d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d851f60f8b93f2576f8bf2ae0388ce260e4b15750ea3fab3be61d9ad99475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdb914a2218ea867a024469bc36719c49a8936546f976f42d6345d32b989eadb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c47468a3052cde7984f8a18263282184ae343c16027f861f88a7d071493d32f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8a514ca2f541c10f89dcd2c17a9ecc6dcc17916fecba2012b8e2c6caecc953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8955d859ef603762f96fe5697f6bf5a51a74a0039e496061130e60592ed2a4a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707ee786d60c74a07741097c410f0305f521181d5abf0cc7d3f51d49912e2cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c4c3fcb7f6477e7cfa33faee24bb6d059f4609ae155d1d91eead0928b49f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5be9e3cfc3452d09a95210f19e11a768896408ff5f79d8550a13d12e189e222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae3ef421c842279a8a47cc7abd3c722aca85a6b694f8345a73684b27ca612856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39651134a96b977152143d14e67311b94904312a132249f8a823448b31e0d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3bf41b96f9ffdea046bc943b7bd665f50eb432fc7bb92d31a673dac06d5d5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f3d9ddca9e54cc67f95a8ae43275a21b9b504527a56928b8ff30968ec4b783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a1f2d314be02ed973133a4c1484a79ebefdec35339e640898be93ece5a6ec8`.

I checked evidence commit `3ea0b44` against the private Go 1.27.0 source. Both helpers move the selected pivot to the front before comparing and scan inclusive remaining endpoints in left-then-right order. Ordinary partition places the pivot at the right stop after the scans cross and reports already partitioned precisely when it did no cross-swap. Equal partition keeps the pivot at the front, uses it as the first comparison operand on both scans, and returns the first index after the accepted group. That group is equal to the pivot when the pivot is minimal. A callback panic preserves the initial pivot move and completed cross-swaps and skips the pending writes.

I ran `go run ./difftest/slices/partition` and reproduced 6,482 boundaries per pair and 20,000 cases per pair for each seed 17, 2718 and 65537 on pinned native Go and compiled Lean. Six independent literal fixtures also passed with `go run ./difftest/slices/partition/review`. They detect counting pivot-only movement as a cross-swap, rolling back a completed cross-swap on a later panic, and reversing the first comparator operands in equal partition. The controls also cover a pivot above the minimum, duplicate pivot values, unchanged guards and no callback on a singleton. [Independent control](../../../difftest/slices/partition/review/main.go)

The scope covers valid int64 ranges with the pivot inside a nonempty interval and scripted, non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the claim.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
