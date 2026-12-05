# Independent review of `hash/fnv.sum32.Sum32`

**Verdict: FAITHFUL**

The pinned method dereferences and converts the unsigned word without a write. The model theorem is the identity on all 32-bit words. The control installs 0xdeadbeef by direct in-package construction, reads twice, and compares the underlying receiver. Low-half truncation would disagree.

The exact differential passed 61,052 profiles per variant, including all single bytes at four fixed starting states and PCG seeds (17,0), (103,0), and (2027,0) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `7700165e90d4bf67505440658b8409c1b5b71ae4149c1744a0a3f4feb70f19e4`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
