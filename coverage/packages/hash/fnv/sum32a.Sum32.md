# Independent review of `hash/fnv.sum32a.Sum32`

**Verdict: FAITHFUL**

The pinned FNV-1a accessor reads the full unsigned word without updating it. The model theorem is the identity on all 32-bit words. The in-package fixture bypasses unmarshaling and checks two reads of 0xdeadbeef against the raw receiver. Low-half truncation would disagree.

The exact differential passed 61,052 profiles per variant, including all single bytes at four fixed starting states and PCG seeds (17,0), (103,0), and (2027,0) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `d1705bbc90aa3abb5ad9da93cb337a85a62acf76f87010534d5ce06426baed82`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
