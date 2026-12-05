# Independent review of `go/doc.reader.computeMethodSets`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e4eb2450d7eef0f0838c34eb24e4d9e1e0762b5fdf85b8956a8a5fc2c058860`

The pinned source promotes methods for structs before it processes any shadowed predeclared names. Each promotion starts at depth one, with a fresh visited map and no inherited pointer. The model proves that the scheduled promotions precede all scheduled field edits, including suppression of edits after a promotion panic. Positive promotion levels cannot change the level-zero candidate set used by later walks in the modeled graph. Map order is supplied, and recursive promotion and field edits use the existing delegate models. [Model](../../../lean/GoLean/Go/Doc/ComputeMethodSets.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 12 fixed and 60,000 randomized profiles using PCG seeds 17, 2718, and 65537, stream 0. The independent control supplies a struct and a non-struct with the same embedded method, then a fixup that removes one anonymous field before panicking on a nil target. It observes struct-only promotion, the retained first edit, and no visit to the later target. Moving the fixups ahead of promotion fails the control. [Comparison](../../../difftest/go/doc/compute-method-sets/check.go) · [Reviewer control](../../../difftest/go/doc/compute-method-sets/review/main.go)
