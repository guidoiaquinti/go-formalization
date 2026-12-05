# Independent review of `index/suffixarray.recurse_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof establishes the sorted permutation, retained packed tail, and scratch selection and head markers. Independent mutations choosing middle scratch on a tie or allocating at exact fit failed the proof. The comparison passed 63,493 cases using seeds 17, 2718, and 65537. All seven paired controls passed. Allocation size, intermediate induced sorting and scratch internals remain outside the model.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Ordinary valid packed dense identifier subproblems of length 2 through 44 with fewer distinct symbols than entries and a disjoint optional old scratch. The middle and old scratch lengths are tested up to twice the subproblem length. Checks exact prefix, retained tail, invalidation marker, visibly unchanged unselected scratch and spare backing. Other selected scratch contents and allocation internals are outside scope.

## Prior review history

Reviewed author commit `f165c61` against pinned Go 1.27.0 on darwin/arm64. The source clears the destination prefix and sorts the packed identifier tail into that prefix. It prefers old scratch on a tie, selects the larger middle when available, and uses fresh storage if the chosen length is less than the subproblem length, even when it could hold the alphabet bins. The selected supplied scratch receives -1 from the nontrivial recursive sorter. Native checks both untouched input tails and unselected scratch. The corresponding packed-tail theorem passed the scoped kernel audit.

The focused replay matched 3,493 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. Seven literal fixtures reject nine incorrect observations per width, checking equal and unequal scratch sizes, the allocation cutoff, suffix ordering with repeated identifiers and tail preservation. Valid prepared input has 2 to 44 dense identifiers and a disjoint optional old buffer. Scratch beyond the marker for the selected buffer and internal allocation behavior remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/recurse/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/recurse/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Recurse.lean) · [Comparison](../../../../difftest/index/suffixarray/recurse/check.go)

Evidence SHA-256: `06136ec491af9db1047c8c13071d2c3ca0a3c5d51c4b08c11870b70fd0c48fa8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a2d460a795795f5384de884bebe5de3c438b92b8428877e4a69526844a0e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa695b33c33ab55cb780b4827198cb29b7a608996881905731f12950766d808a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb62ae82c319749de40f223610b9c10e9f60d5755636c7f11de23386f1a8bb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91754c31fef8d440eaadc4e68e8ae59c2bd11c7d3235c9f7a21dbae6c8b95512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78da36c6b2025c6606d69627a49c957fa93d78586fb311bd26d835c3191c3dea`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model sorts the packed tail as a dense 64-bit subproblem, preserving the tail and choosing middle scratch only when strictly longer than old scratch. It uses fresh scratch when the larger candidate is shorter than the subproblem. Seven independent fixtures rejected nine wrong observations per width across prefix order, scratch selection and markers. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,493 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ca90063b3ad06c10389ce17a5e0004901aab7fb9fc42c8f3d9390e8787d5b196`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
