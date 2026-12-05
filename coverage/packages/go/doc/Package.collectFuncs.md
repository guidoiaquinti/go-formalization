# Independent review of `go/doc.Package.collectFuncs`

**Verdict: FAITHFUL**

Evidence SHA-256: `6d5a2ae40d18ea88b07b49aa1bca3bc97d50d8e38ac2404b7e240326688d4cef`

Pinned Go writes an unqualified key for an empty receiver. Otherwise it removes a single leading star and cuts at the first opening bracket before joining the raw name. The Lean proofs characterize both the exact keys and the bindings retained before a nil function. The Go fixture also checks the map identity.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control retained one star from a two-star receiver, preserved the raw name bytes, and observed no writes after the nil entry. It rejected stripping every star. Allocation failure and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/CollectFuncs.lean) · [Comparison](../../../../difftest/go/doc/collect-funcs/check.go) · [Control](../../../../difftest/go/doc/collect-funcs/review/main.go)
