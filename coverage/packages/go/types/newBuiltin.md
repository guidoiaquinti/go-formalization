# Independent review of `go/types.newBuiltin`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source uses the builtin ID to index the name table and returns a fresh object with that name and ID, the canonical Invalid type, and zero remaining fields. The repaired `past_end` theorem uses a kernel-checked table size of exactly 28 and states an independent cutoff. The other equations cover the pinned names, negative bounds, default fields and distinct allocation identities. Exact addresses and panic payload internals remain outside scope. [Model](../../../../lean/GoLean/Go/Types/NewBuiltin.lean) · [Comparison](../../../../difftest/go/types/new-builtin/check.go)

All 36 pinned Go and interpreted Lean cases and six independent controls passed. Appending a spurious ID 28 now fails the exact table-size proof. Changing a pinned name or clearing the Invalid flag also fails a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 5, 3 and 2, respectively. [Reviewer control](../../../../difftest/go/types/new-builtin/review/main.go)

Evidence SHA-256: `7ee4ed38c555e01ca68900d8a6bad1fe5befc0a8baba222d51e6aa5eadedab14`
