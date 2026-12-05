# Independent review of `go/doc.Package.collectTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `42b58b576a62cd4e0588be4ff0c2d637f057cc9ea4a6be733b2d7036f1354586`

Pinned Go tests the exact symbol binding before processing a type. It marks a new type before collecting its six classes of members. The Lean proofs cover skip behavior, staged dispatch and preservation of earlier writes on failure. Member collectors are projected as writes and failures.

The native comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The control checked an earlier member suppressing a later type, and rejected marking a type only after member collection completes. Panic payload and allocation failure are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/CollectTypes.lean) · [Comparison](../../../../difftest/go/doc/collect-types/check.go) · [Control](../../../../difftest/go/doc/collect-types/review/main.go)
