# Independent review of `go/types.NewAlias`

**Verdict: FAITHFUL**

Evidence SHA-256: `ba07231e3eb5ad9485b56781778ffafca428964d0ef725a13b916657ebb5a8c6`

The constructor sets its own origin and preserves the immediate RHS identity while eagerly resolving the terminal. Separate controls reject flattening that RHS and replacing the prior object type.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 1,000 exhaustive fixture rows. Seven fixed reviewer fixtures rejected seven altered observations. The chain and cache identity model is scoped to the finite acyclic fixture domain.
