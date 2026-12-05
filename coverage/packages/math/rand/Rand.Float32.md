# Independent review of `math/rand.Rand.Float32`

**Verdict: HOLLOW**

The pinned method first follows the binary64 path, then rounds the result to binary32 and retries when it becomes one. The model preserves the two rounding stages. The independent control exercises both midpoint classes in sequence, checks the word just below the double-round boundary, and observes exact propagation of source exhaustion after both retries. Removing the binary32 retry fails randFloat32_retryDoubleTie and randFloat32_retryBothStages.

The shared comparison covers 51,022 finite lawful source scripts per method on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Floats`. The proof checks key boundaries and retry behavior. Other bit results are checked by differential tests.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The theorems fix selected boundary results and retry cases. They leave general two-stage rounding, output bits, exact pull counts, and exhaustion for arbitrary scripts unproved.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `80a8b947617eebf91d82c4115f9348fd659df3668a447f27f3e5a4946dddbb5f`
