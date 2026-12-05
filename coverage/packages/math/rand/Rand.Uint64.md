# Independent review of `math/rand.Rand.Uint64`

**Verdict: HOLLOW**

The pinned method calls Source64 once when available. Otherwise it places the high 32 bits of the first Int63 reply in the low lane and the low 32 bits of the second reply in the high lane. The proof checks both branches and callback panic order. The independent control uses distinct bit patterns and checks both call counts and the second callback panic. A bounded kernel check found the same fixed input disagreed with a mutant that shifted the upper lane by 31 bits.

The shared comparison covers 102,013 profiles per method, including 13 boundary cases and both source interfaces for samples seeded with PCG (17,0), (103,0), and (2027,0). Ran the comparison on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Words`. Generator state evolution and statistical properties are outside claim scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The registered equations characterize successive narrow replies and narrow-source panics, and the successful wide reply. They leave the claimed panic behavior for a wide-source failure and an absent receiver/source outside the registered theorems.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `85329fa6059d6dc0c3bcb3f4bb1729e8837b6d24ea2f326c11568792fceaf57b`
