# Independent review of `runtime.markBits.setMarkedNonAtomic`

**Verdict: FAITHFUL**

Evidence SHA-256: `99a472641eaf3fccdac5e889c50eec51a55e8a0a4e022ac999658df87758879a`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1251–1253`. Uses an ordinary byte assignment. A two-byte trace reaches the second byte through advance, then sets the low bit without disturbing the prior byte or following sentinel.

The focused Lean build and all 65,536 byte/mask pairs passed on pinned darwin/arm64, with the index drawn from eight rotating uint64 boundary values. The independent control passed six Lean literals and six alternate checks, four native single-step cases, and one native trace over two adjacent live bytes with a third sentinel. Concurrency and memory ordering remain outside the isolated model. [Independent control](../../../difftest/runtime/mark-bits/review/main.go)
