# Independent review of `go/doc.reader.filterSpec`

**Verdict: FAITHFUL**

Evidence SHA-256: `8fb84e2aa0f6e7a8fd5ee3ce5531943d8240abe7d68c8f917aefbcd19b5e6612`

The pinned source filters the RHS before choosing whether to compact identifiers or preserve their positions with underscores. Only a value declaration with a surviving exported name reaches type filtering. The type declaration branch resolves the owner before filtering the body, leaves type parameters alone, and records hidden predeclared names. The model captures the timing of the RHS writeback, the projected name-slice changes, and the fresh owner insertion before a later panic. The recursive type and composite-expression effects and shadow-map storage are projected. [Model](../../../lean/GoLean/Go/Doc/FilterSpec.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 12 fixed and 60,000 randomized profiles from PCG seeds 17, 2718, and 65537, stream 0. The independent native control makes a typed value declaration whose entire RHS is removed. Choosing the name mode before RHS filtering leaves an extra underscore slot and fails the control. Further checks observe owner creation before a bad type body panics and preserve type parameter constraints through a successful call. [Comparison](../../../difftest/go/doc/filter-spec/check.go) · [Reviewer control](../../../difftest/go/doc/filter-spec/review/main.go)
