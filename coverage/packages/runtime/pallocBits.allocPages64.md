# Independent review of `runtime.pallocBits.allocPages64`

**Verdict: FAITHFUL**

Evidence SHA-256: `5670e8765364f12bfe681657c03837d2f294a69e47311789e04140945dd394db`

Reviewed pinned Go 1.27.0 `src/runtime/mpallocbits.go:376–378`. ORs the allocation bitmap into one word selected by a valid page index, keeping all other words unchanged.

On darwin/arm64, the focused Lean build and 60,768 source rows passed with seeds 17, 2718 and 65537. Five independent native and Lean literal fixtures compared all eight words of each mutation and rejected eighteen alternative receipts. The reviewed domain is a 512-page bitmap with indices 0 through 511, positive in-bounds ranges and arbitrary uint64 block masks. [Independent control](../../../difftest/runtime/page-bits/review/main.go)
