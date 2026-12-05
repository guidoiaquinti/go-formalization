# Independent review of `encoding/binary.ensure`

**Verdict: FAITHFUL**

## Current revalidation

The proof preserves the old bytes through capacity on growth, identifies the appended view and covers the negative-count panic. The native control checks visible and spare backing bytes. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `3c41640b0ac4d801ebabd90de73d71ebf76677acd7b98ecb94662b830c2b934f`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `c30a862710356b55b0f49f6a428d9224c536504d33c5b72ad64dd2de9f0fe593`.


The three equations determine negative failure, reuse, and allocation with full old backing copied and added cells zeroed. The control rejects copying only visible bytes, unconditionally allocating, and dropping the appended view. Native pointer and write-through observations supplement the slice geometry model.

Pinned Go 1.27.0 darwin/arm64 comparison passed 66,103 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 9 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/Ensure.lean) · [Comparison](../../../../difftest/encoding/binary/ensure/check.go) · [Reviewer control](../../../../difftest/encoding/binary/ensure/review/main.go)

Previous evidence digest `f04b829f72141cd297bf0eb4f34cee31643cbdf00d7e18a01bc5d3ec546c01a7`.

Previous evidence digest `7e393aa994416afa1a0200ae6a56480be809b29c89dae8eff23a9e63c6208631`.
