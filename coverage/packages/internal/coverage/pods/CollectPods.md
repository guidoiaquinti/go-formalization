# Independent review of `internal/coverage/pods.CollectPods`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d11df3be02df4666af8d6ec9a6d153d0527f534582dd9bc6d0e7d23a0d0e349`

Pinned Go reads directories in caller order, skips directory entries, and tags each file with the index of its directory before grouping. The Lean theorem states the same transformation over supplied directory snapshots. The first read error returns its original path and discards earlier discoveries. The model represents each Go path byte as one Lean character and the harness compares byte codes directly.

The native comparison passed 51,012 profiles on Go 1.27.0, Darwin arm64, using seeds 17, 103 and 2027. Cases include non-ASCII names, repeated directories, and read failures. The reviewer control distinguishes directory order from lexical path order and rejects returning partial pods after an error. Warning output, filesystem races and detailed host errors are outside scope.

[Model](../../../../../lean/GoLean/Internal/Coverage/PodsDirectories.lean) · [Comparison](../../../../../difftest/internal/coverage/pods/directories/check.go) · [Control](../../../../../difftest/internal/coverage/pods/directories/review/main.go)
