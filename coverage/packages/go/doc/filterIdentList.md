# Independent review of `go/doc.filterIdentList`

**Verdict: FAITHFUL**

Evidence SHA-256: `2e38d1397dd8cf318759ed82e4744fa51521b4f00389526107fdd31add70234d`

Compacts exported identifiers in order into the original backing prefix and returns that alias slice with unchanged capacity and nilness. The first nil entry causes a panic after preceding writes.

The Lean theorem states stable prefix compaction with the untouched backing suffix. The native control checked Unicode export classification, stable order, capacity and backing aliasing. Copying into a fresh slice failed the control.

Same-package pinned Go overlay and compiled Lean. All 364 ternary sequences through length five, nil slice, 16 Unicode/storage boundaries and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0), totaling 51,381 per declaration.

Models raw identifier names, pointer identity tokens, and full backing contents. The native comparison observes returned aliasing and capacity. Panic payload, concurrent mutation, and malformed slice headers are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/IdentList.lean) · [Comparison](../../../../difftest/go/doc/ident-list/check.go) · [Reviewer control](../../../../difftest/go/doc/sorted-ident-review/main.go)
