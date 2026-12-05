# Independent review of `runtime.copyMemProfileRecord`

**Verdict: FAITHFUL**

Evidence SHA-256: `2a63d3f2780998304444daf3ce47fbeda9e3d7ca54a982d88c6436d41fb6d4c0`

The pinned uninstrumented declaration stores both object counts, multiplies each count by the signed object size with Go's 64-bit wraparound, copies at most 32 raw stack slots and clears the remaining slots. The accounting theorem proves both products, the original counts and the slot count. The slot theorem covers each destination index, including zero padding. Sanitizer instrumentation and invalid destinations are outside the claim.

The registered comparison calls the exact declaration through an in-package bridge on Go 1.27.0 darwin/arm64. Its independent oracle uses arbitrary-precision arithmetic reduced to signed 64 bits and compares every destination slot across 156 explicit records and 60,000 cases from PCG seed pairs `(17,0)`, `(103,0)` and `(2027,0)`.

The reviewer control reuses a populated destination as its own input, first at full length and then at three slots. With object size -3 and counters at the signed extrema, it requires byte counts of MinInt64 and MinInt64+3. After the shorter copy it checks that slot 2 remains populated after the embedded zero at slot 1 and that slot 3 and the remaining tail are zero. A copy-only implementation leaves slot 3 populated, and a scanner stopping at an embedded zero loses slot 2.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=copyMemProfileRecord` and `go run difftest/runtime/profile-record-copy/review/main.go`.

A temporary copy-only bridge that omitted the tail clear failed this subtest at the three-slot copy. Slot 3 still held the old nonzero PC.
