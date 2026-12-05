# Independent review of `hash/fnv.sum32.Write`

**Verdict: FAITHFUL**

The pinned loop multiplies modulo 2³² and then XORs a zero-extended byte before storing the final word. The Lean stage and composition theorems identify the recurrence, count and success, and consecutive writes. The control compares nil, split and full writes directly from raw word 0xdeadbeef. Input 80ff01 produces 0x185f29e9, while XOR before multiplication produces 0x709798a5.

The exact differential passed 61,052 profiles per variant, including all single bytes at four fixed starting states and PCG seeds (17,0), (103,0), and (2027,0) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `4e53b958bcc56462ee2f79dbea3502f40563861ab5d53f8a9f5d1c750c542940`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
