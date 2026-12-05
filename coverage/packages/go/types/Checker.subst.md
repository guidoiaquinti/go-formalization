# Independent review of `go/types.Checker.subst`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 wrapper asserts the availability of an expansion or context before inspecting the mapping. An empty map preserves the original type, including nil. With a nonempty map, basic descriptors pass through, type parameters use the map lookup, and other types delegate. The proof for the delegated branch quantifies over its callback and specifies the original descriptor and mapping as arguments as well as the complete returned outcome. Checker mutation and recursive substitution are outside scope. [Model](../../../../lean/GoLean/Go/Types/CheckerSubst.lean) · [Comparison](../../../../difftest/go/types/checker-subst/check.go)

All 88 pinned Go and interpreted Lean cases and seven independent model controls passed. Moving the empty-map branch before the assertion, delegating with an empty map, looking up basic descriptors, skipping parameter lookup, and bypassing recursive delegation each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2, 3, 4 and 6 respectively. [Reviewer control](../../../../difftest/go/types/checker-subst/review/main.go)

Evidence SHA-256: `c0cef0bf34e4445384915371544f3cf91e7e0123c639c774a77927632e55b424`
