# Independent review of `runtime.copyBlockProfileRecord`

**Verdict: FAITHFUL**

Evidence SHA-256: `d6c3e670c69e12f1cfa80294ce853a96f4524a6eec28f52419534045cd45c3b9`

The pinned uninstrumented declaration transfers Count and Cycles and copies at most 32 raw stack slots without expansion, then clears the remaining slots. The accounting theorem preserves the scalar values and proves the produced length. The slot theorem shows the index-for-index source mapping and zero padding. Sanitizer instrumentation and invalid destinations are outside the claim.

The registered comparison calls the exact declaration through an in-package bridge on Go 1.27.0 darwin/arm64 and compares both counters and every slot across 156 explicit records and 60,000 cases from PCG seed pairs `(17,0)`, `(103,0)` and `(2027,0)`.

The reviewer control copies the full populated destination in place with distinct signed-extreme counter values, then reuses that destination as a three-slot input with changed counters. An embedded zero at index 1 must preserve index 2, and truncating the reused input must clear the old nonzero index 3 and subsequent tail. Swapping the two counters, stopping at the first zero or skipping the clear each gives a distinct mismatch in that control.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=copyBlockProfileRecord` and `go run difftest/runtime/profile-record-copy/review/main.go`.

A temporary copy-only bridge that omitted the tail clear failed this subtest at the three-slot copy. Slot 3 still held the old nonzero PC.
