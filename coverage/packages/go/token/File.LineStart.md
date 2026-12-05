# Independent review of `go/token.File.LineStart`

**Verdict: FAITHFUL**

The source resolves the physical line table using one-based numbering and rejects both invalid bounds. The kernel witnesses check the first and later lines and both panic tags. The native control retains alternative directives to distinguish physical resolution and tests both panics.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,254 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileEndDisplay.lean) · [Comparison](../../../../difftest/go/token/file-end-display/check.go)

The Lean kernel rejected treating the line number as a zero-based index.

Evidence SHA-256: `3e706881d952a64169ad1caff86d794d9c92552e1eb244e8653135ed2399b516`
