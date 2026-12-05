# Independent review of `go/doc.Package.collectValues`

**Verdict: FAITHFUL**

Evidence SHA-256: `c86029f4aa10e5d39b01d75920779a86fe34306968518ef19fdfe0ee85970c03`

Pinned Go writes exact name keys in the original symbol map as it encounters them. The Lean proofs characterize the resulting lookups and panic behavior, including writes that survive a nil value and nil receiver or map behavior. The native fixture also checks the map and input value identities.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The native reviewer control checked raw bytes, an empty name, an unrelated false binding, and the absence of writes after the first nil value. It rejected skipping the nil value. Allocation behavior and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/CollectValues.lean) · [Comparison](../../../../difftest/go/doc/collect-values/check.go) · [Control](../../../../difftest/go/doc/collect-values/review/main.go)
