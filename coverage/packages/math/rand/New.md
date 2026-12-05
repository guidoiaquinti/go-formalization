# Independent review of `math/rand.New`

**Verdict: HOLLOW**

The pinned method stores the source interface and a cached Source64 assertion, leaving both read fields zero. The Lean theorem checks those projected fields. The independent native control checks five source classes, including typed nil with and without Source64, exact cached interface identity, fresh allocation, and no delegate calls. Dropping the cached Source64 field failed the field theorem.

The shared comparison covers 51,012 profiles each for Rand.Perm and Rand.Shuffle and five constructor classes with paired calls on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0) for Perm and (17,1), (103,1), and (2027,1) for Shuffle. The independent overlay passed via `go run ./difftest/math/rand/permutation/review`.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The theorem proves the source tokens and zero cache fields. The model omits allocation identity and source call events, so the distinct allocation and no-callback guarantees are checked only in Go.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `ff1ccd5cfb78154dfd66a6de0c347ad406fbb5b6d26fdcc87b4b4bab04176fa5`
