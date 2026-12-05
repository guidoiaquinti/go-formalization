# Independent review of `math/rand.Rand.Shuffle`

**Verdict: HOLLOW**

The pinned method walks backward and chooses the 63-bit reducer above the narrow limit and the scaled reducer below it. The independent narrow script observes the exact swaps (3,3), (2,1), and (1,0) after one rejected draw. At size MaxInt32+1, an independent native control observes the wide branch’s first index and interrupts immediately with a callback panic. This requires no large allocation or long traversal. Moving the width boundary by one falsified randShuffle_wideFirst.

The shared comparison covers 51,012 profiles each for Rand.Perm and Rand.Shuffle and five constructor classes with paired calls on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0) for Perm and (17,1), (103,1), and (2027,1) for Shuffle. The independent overlay passed via `go run ./difftest/math/rand/permutation/review`.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The theorems cover singleton and two concrete callback-panic traces. They do not establish descending swap order, the reduction-width branch at arbitrary indices, the exact pull transcript, or other termination paths.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d3632c37a821cba60b724ff192b7439987b3e2db8b3537885427b2a51dda82f9`
