# Independent review of `hash/fnv.sum64.Sum64`

**Verdict: FAITHFUL**

The source dereferences the typed accumulator and returns its entire unsigned 64-bit value without writing. The model theorem is the identity. The independent fixture reads 0xfedcba9876543210 twice and checks the raw word, distinguishing truncation to 32 bits.

The exact differential passed 50,009 states per variant, including eight boundaries and PCG seeds (17,18), (103,104), and (2027,2028) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `1e75cacb957f0759b0dbe195eaaa959ba6335a5c3e9f83fada6fa9ee23016d97`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
