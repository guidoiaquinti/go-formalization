# Independent review of `math/rand.Rand.Float64`

**Verdict: HOLLOW**

The pinned method converts the Int63 word to binary64, scales by an exact power of two, and retries when the result reaches one. The model rounds to nearest with ties to even. The independent control compares the input immediately below the midpoint with the midpoint itself, and checks the exact next result and draw count. Removing the retry fails randFloat64_retryTie.

The shared comparison covers 51,022 finite lawful source scripts per method on Go 1.27.0 darwin/arm64. The independent controls passed via `go run ./coverage/packages/math/rand/controls/Floats`. The proof checks key boundaries and retry behavior. Other bit results are checked by differential tests.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The theorems fix the last result below one and the retry at a particular tie. They leave general nearest-even conversion and output bits, retry count for arbitrary scripts, and exhaustion unproved.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `cdcd52bdd9b23ac9b2edb641b28e33ac761c81615084e61bcb5ac9d9ad559758`
