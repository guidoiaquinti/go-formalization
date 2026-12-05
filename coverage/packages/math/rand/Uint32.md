# Independent review of `math/rand.Uint32`

**Verdict: FAITHFUL**

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The installed-source and scripted Int63 scopes remain supported. Both comparisons and controls passed on the current tree.

Evidence SHA-256: `8bbf6b9f157621e2f94d7bd3fe5a50d3f866454e769a7fc50edffe0f8780b563`


The independent review checked the installed global generator path and Rand.Uint32 delegation. The theorem fixes the high 32 bits of one Int63 reply and exact callback attempts for success, callback panic, or nil source. The direct Go oracle checks panic identity and the nil-source category. The control rejects low-word truncation and verifies that a Source64 still uses Int63. The replay passed 51,510 profiles across 510 boundaries and PCG (17, 0), (103, 0), and (2027, 0). Default initialization and concurrency are outside the claim.

The registered comparison and control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Math/Rand/GlobalUint32.lean) · [Comparison](../../../../difftest/math/rand/global-uint32/check.go) · [Reviewer control](../../../../difftest/math/rand/global-uint32/review/main.go)

Previous evidence digest `0227656e5683b4688b8295750e1f9d6a6c4b575f63d6a79f116bd40e6339648b`.
