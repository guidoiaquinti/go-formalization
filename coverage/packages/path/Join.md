# Independent review of `path.Join`

**Verdict: FAITHFUL**

## Current revalidation

The proof preserves the joined elements in source order, skips empties and then normalizes. The control distinguishes a later slash-prefixed element from a reset to a new root. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `6c3f77eee1feaebd1c9ba6ab36a773eb694ad69ac2c6739f2f007e1474822caa`

Independent revalidation passed 60,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 2718 and 65537. The reviewer checked joining later rooted fragments against the pinned source and the registered native control.

The proof covers arbitrary byte-list arguments. It finds the first nonempty element, retains its bytes, and places one slash before each later nonempty element. It delegates normalization to Clean. Go may append extra slashes for empty elements after the first nonempty element. These separators collapse during normalization and retain the original root status. The proof covers byte-output composition. A general proof of Clean and native allocation and capacity are outside this review. [Model](../../../lean/GoLean/Path/Normalize.lean)

The public Go call and the compiled model matched the independent byte-string oracle on 524 boundary inputs and 60,000 cases seeded with 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The reviewer control confirms that joining `"a", "", "/b"` returns `a/b` and rejects resetting the result at the later rooted element. An all-empty input returns the empty string. [Comparison](../../../difftest/path/normalize/check.go) · [Reviewer control](controls/Normalize/main.go)

Previous evidence digest `9bf7f1c6ed39e47f5e27a6d043165e38bb9cf2c27b4304159266be966fe14bcf`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
