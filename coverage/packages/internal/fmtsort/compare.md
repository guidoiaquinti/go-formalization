# Independent review of `internal/fmtsort.compare`

**Verdict: FAITHFUL**

Evidence SHA-256: `97da96f8af6fcf2d7080e04eb98dfbac04b045bdf6395cf956485e5150c2d9d7`

Pinned Go applies the scalar order to reflected scalars and lexicographic order to complex, array and struct values. The Lean theorems characterize all eight registered profiles and unlike modeled constructors. Native replay checks the correspondence of raw float bits, NaN classification and reflected values.

The shared comparison passed 51,576 comparator profiles using seeds 17, 103 and 2027, plus 24 nil-comparison cases. The native control checked unlike types, NaN ordering, and second-component ties. It rejected ordinary float comparison without a NaN branch and inspecting only the first array element. Other reflected types, nested composites and invalid values are outside scope.

[Model](../../../../lean/GoLean/Internal/FmtSort/Compare.lean) · [Comparison](../../../../difftest/internal/fmtsort/compare/check.go) · [Control](../../../../difftest/internal/fmtsort/compare/review-order/main.go)
