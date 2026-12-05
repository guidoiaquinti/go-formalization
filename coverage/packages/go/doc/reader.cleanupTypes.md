# Independent review of `go/doc.reader.cleanupTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `29de96ed94262a3d5e7d3cd386b3e2401f98c72a1e1aaf25401cf9febc626ad2`

The pinned source deletes every undeclared or invisible type. Before deletion it rescues values and factory functions of undeclared predeclared types and qualifying visible types. A rescued factory overwrites any existing binding. A method fills an absent binding only, and predeclared types contribute no methods. The general theorems characterize surviving keys, append order for values, and the final function lookup for a supplied enumeration. The model projects name classification and member identity and assumes initialized maps with type names matching their keys. Map iteration order remains an input. [Model](../../../lean/GoLean/Go/Doc/CleanupTypes.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 12 fixed and 60,000 randomized profiles using PCG seeds 17, 2718, and 65537, stream 0. The independent control confirms factory overwrite, method insertion into an unoccupied slot, preservation of a present nil binding, suppression of predeclared methods, and deletion of invisible and undeclared types. Treating the present nil binding as absent allows the method to replace it and fails the control. [Comparison](../../../difftest/go/doc/cleanup-types/check.go) · [Reviewer control](../../../difftest/go/doc/cleanup-types/review/main.go)
