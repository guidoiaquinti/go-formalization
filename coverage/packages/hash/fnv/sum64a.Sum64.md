# Independent review of `hash/fnv.sum64a.Sum64`

**Verdict: FAITHFUL**

The FNV-1a accessor also directly returns the unsigned receiver word. The model theorem covers all 64-bit states. The independent fixture repeats the read of high-bit word 0xfedcba9876543210 and checks raw state, detecting truncation to 32 bits.

The exact differential passed 50,009 states per variant, including eight boundaries and PCG seeds (17,18), (103,104), and (2027,2028) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `a46bf8c768f8d1ee999ce8167e3b105442d6c2d97ebec53e0dea78c09b79a04b`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
