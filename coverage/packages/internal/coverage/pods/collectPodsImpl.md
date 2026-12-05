# Independent review of `internal/coverage/pods.collectPodsImpl`

**Verdict: FAITHFUL**

Evidence SHA-256: `4b6137638d41db00b88d7d6eca8e3fa2a5cec98d9c628da5b3bb8d23ef7871e7`

Pinned Go groups each matching counter file with the first metadata path for its tag. The Lean proofs characterize membership, pairwise ordering, and the explicit-file wrapper's unassigned origins. The native comparison samples Go filename parsing and PID conversion. Warning output is outside the grouping claim.

The comparison passed 51,008 profiles using seeds 17, 103 and 2027. The native control distinguishes first from last metadata selection, retains duplicate counter paths, skips an orphan, and checks both origin ordering and the explicit-file origin sentinel.

[Model](../../../../../lean/GoLean/Internal/Coverage/Pods.lean) · [Comparison](../../../../../difftest/internal/coverage/pods/collect/check.go) · [Control](../../../../../difftest/internal/coverage/pods/collect/review/main.go)
