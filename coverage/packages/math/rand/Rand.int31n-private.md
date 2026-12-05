# Independent review of `math/rand.Rand.int31n`

**Verdict: HOLLOW**

The pinned helper multiplies the high 32 bits of the source reply by the bound, rejects when the low word lies strictly below the threshold, and returns the product's high word. The Lean model states the equivalent unsigned remainder threshold and tracks finite script exhaustion. For bound three, an independent script gives the low word exactly one and accepts immediately. A zero word followed by this tie requires two draws; a zero word alone propagates the exact source panic on the second draw. Reversing the threshold comparison fails the kernel's zero-rejection theorem.

The exact scoped comparison passed 51,008 profiles per declaration on Go 1.27.0 darwin/arm64. The differential uses 17,000 scripts per PCG seed (17,0), (103,0), and (2027,0), plus eight boundaries per method. The independent overlay passed via `go run ./difftest/math/rand/int-range/review`. The claim covers lawful scripted Int63 replies and observed pulls. Statistical quality, concurrency and arbitrary source internals are outside scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The range theorem and empty and selected rejection cases leave arbitrary threshold crossings, repeated rejections, exact high-word values and draw counts unproved.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `3741d4b147970650cc0655a3feeb2f5fe3b131ebb75b8a7150fca758cdfe064d`
