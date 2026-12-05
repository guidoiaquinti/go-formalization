# Independent review of `runtime.pcdatastart`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source reads the selected uint32 from the trailing offset table. The theorem characterizes every in-bounds selection by the prefix before its target. The native fixture checks that the contiguous test table starts immediately after the descriptor's final field and exercises only valid indices. Native table lengths are one through eight and test offsets are bounded to 16 bits. Invalid indices, table construction and PC data decoding remain outside scope. [Model](../../../lean/GoLean/Runtime/PCDataStart.lean) · [Comparison](../../../difftest/runtime/pcdata-start/check.go)

All 60,036 pinned Go and interpreted Lean cases and four independent model controls passed. Advancing one slot, halving the index, and dropping the high byte of a tested offset each failed the registered theorem. With the proof omitted for negative control, those mutations failed reviewer rows 1, 2 and 2, respectively. [Reviewer control](../../../difftest/runtime/pcdata-start/review/main.go)

Evidence SHA-256: `3c4ec01515456b44bdad31e44b9048fd5e55568c1389b103c6b529ba10cac319`
