# Independent review of `index/suffixarray.recurse_32`

**Verdict: FAITHFUL**

Reviewed author commit `f165c61` against pinned Go 1.27.0 on darwin/arm64. The source clears the destination prefix and sorts the packed identifier tail into that prefix. It prefers old scratch on a tie, selects the larger middle when available, and uses fresh storage if the chosen length is less than the subproblem length, even when it could hold the alphabet bins. The selected supplied scratch receives -1 from the nontrivial recursive sorter. Native checks both untouched input tails and unselected scratch. The corresponding packed-tail theorem passed the scoped kernel audit.

The focused replay matched 3,493 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. Seven literal fixtures reject nine incorrect observations per width, checking equal and unequal scratch sizes, the allocation cutoff, suffix ordering with repeated identifiers and tail preservation. Valid prepared input has 2 to 44 dense identifiers and a disjoint optional old buffer. Scratch beyond the marker for the selected buffer and internal allocation behavior remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/recurse/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/recurse/review`.
Evidence SHA-256: `e8f301a05321818cdfca6d3534960f1e6a86a352d7b432cbf285ee657cdd55c7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6493475803d6b80bcd0c9568da7df41e5cab458916a1f6f471f0246bc3796888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97cb811bc9d09d5f8dffaba0cdb0a9869ef592a7c11a26e7bdbfb43b1f096124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec2df353d48cf3ae78dbe1ec2910688bae69b4f9d192d1660f688fac5cf3b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c90dd4822b2edc6041201ba02929f6de9a43fb08cf23590dd4d4f98726427e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b1316c946cbceca8ccdd1f310a0800b58361843dd2de5d602f67d2598ba4d4`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model sorts the packed tail as a dense 32-bit subproblem, preserving the tail and choosing middle scratch only when strictly longer than old scratch. It uses fresh scratch when the larger candidate is shorter than the subproblem. Seven independent fixtures rejected nine wrong observations per width across prefix order, scratch selection and markers. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,493 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8a73f1a40b66cf2c6512ae6ddacbce0f0e035b2ff90fe8dec1981df2fdebde5d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
