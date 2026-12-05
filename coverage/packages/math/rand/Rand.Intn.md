# Independent review of `math/rand.Rand.Intn`

**Verdict: FAITHFUL**

The pinned function validates n before calling its source and selects the 31-bit path through MaxInt32, then the 63-bit path on a 64-bit platform. The model retains the original Int63 words until this choice, discards the low 32 bits for the narrow path, and reuses the bounded models. Independent scripts deliberately share a first source word whose upper 31 bits are rejected at MaxInt32 and whose lower 31 bits give five at the next bound. The original source consumes two draws in the narrow case and one in the wide case. The control confirms panic-before-draw for a zero bound. A mutant that selects the narrow path only strictly below MaxInt32 fails the branch proofs.

The exact scoped comparison passed 51,008 profiles per declaration on Go 1.27.0 darwin/arm64. The differential uses 17,000 scripts per PCG seed (17,0), (103,0), and (2027,0), plus eight boundaries per method. The independent overlay passed via `go run ./difftest/math/rand/int-range/review`. The claim covers lawful scripted Int63 replies and observed pulls. Statistical quality, concurrency and arbitrary source internals are outside scope.

An independent reviewer confirmed the recorded dispatch claim and replayed all five comparisons and five controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `42c306642023baced51806957319b52926c40cc33e171afdaa79e69c5747155b`
