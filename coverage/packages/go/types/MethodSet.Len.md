# Independent review of `go/types.MethodSet.Len`

**Verdict: FAITHFUL**

Evidence SHA-256: `48c7e363907db30e516b6960b766bad41c6f2605cee1aae6bc5cdb9849df052e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `db92bd03480eab798c4ea196ca212ea14b07514248a5f6802b9e588893258a86`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `759817dc22e3fcb744057fc7329466b3b56bbb4d5b997754fe562802addf08a1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24011d0f498056340e98badfb675876e9a939f9d919873edf69077e430c674be`.

The method returns the stored selection count. The fixed fixtures cover nil, empty and populated sets and distinguish a zero result for a nil receiver from its panic.

I independently replayed the exhaustive pool of 9,409 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Five fixed Go and Lean fixtures distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/methodset-views/review/main.go`.
