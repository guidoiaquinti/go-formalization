# Independent review of `hash/fnv.sum32a.Write`

**Verdict: FAITHFUL**

The pinned FNV-1a loop XORs a zero-extended byte before multiplication modulo 2³², then stores the result and reports the full count and nil error. The Lean theorems establish the recurrence, count and composition. The control checks nil, split and full writes from 0xdeadbeef. Input 80ff01 produces 0x709798a5, while multiplication before XOR produces 0x185f29e9.

The exact differential passed 61,052 profiles per variant, including all single bytes at four fixed starting states and PCG seeds (17,0), (103,0), and (2027,0) on Go 1.27.0 darwin/arm64. The shared in-package control passed via `go run ./difftest/hash/fnv/state-review`, distinguishing four truncated accessor expectations and two swapped-order write expectations. Nil receiver panics and concurrency remain outside the modeled claims.

The Lean kernel rejected the corresponding truncated accessor or swapped recurrence mutation.

Evidence SHA-256: `49410d3779f5141c5ad488cb6971e59149b0570be42f7859d3f349aec5a17beb`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
