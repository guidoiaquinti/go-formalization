# Independent review of `go/doc.reader.filterSpecList`

**Verdict: FAITHFUL**

Evidence SHA-256: `6441ec80b4387610fdb48766568e75965329f96e865bde54b6d9f14dde5bcbd8`

Pinned Go prepares implicit constant types before compacting survivors into the original backing slice. The Lean proofs characterize propagation, a preprocessing panic, and stable compaction with retained effects. The model delegates filterSpec and assumes distinct mutable spec occurrences.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The native reviewer control checked copying an inherited type at the new position, resetting inheritance after an exported spec, and preserving survivor order and slice capacity. It rejects skipping constant preprocessing.

[Model](../../../../lean/GoLean/Go/Doc/FilterSpecList.lean) · [Comparison](../../../../difftest/go/doc/filter-spec-list/check.go) · [Control](../../../../difftest/go/doc/filter-spec-list/review/main.go)
