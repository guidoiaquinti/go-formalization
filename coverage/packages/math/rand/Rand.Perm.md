# Independent review of `math/rand.Rand.Perm`

**Verdict: HOLLOW**

The pinned method visits increasing indices and performs two inside-out writes per iteration. The model preserves the first draw at size one, which affects subsequent draws even though its selected index must be zero. The independent four-element script includes an explicitly rejected source word, returns [1, 2, 3, 0], and requires exactly five pulls. The singleton script requires one pull and the empty case requires none. Skipping the first draw failed the singleton and inside-out Lean theorems.

The shared comparison covers 51,012 profiles each for Rand.Perm and Rand.Shuffle and five constructor classes with paired calls on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0) for Perm and (17,1), (103,1), and (2027,1) for Shuffle. The independent overlay passed via `go run ./difftest/math/rand/permutation/review`.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The theorems specify empty and singleton inputs and one three-item script. They do not establish the inside-out recurrence, exact draw count, or negative or exhausted behavior for arbitrary supported inputs.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `931019f8b33ff6c8fe64480ab864c3ce9178427687829382b1aa1a5cd254786a`
