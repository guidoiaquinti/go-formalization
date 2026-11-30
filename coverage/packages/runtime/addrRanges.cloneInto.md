# Independent review of `runtime.addrRanges.cloneInto`

**Verdict: FAITHFUL**

Evidence SHA-256: `c9b467adf3724c39ebf5023eee13eae84533137722860df1fc135817894248ee`

Native fixtures distinguish exact-capacity reuse from reallocation, and prove that a smaller destination grows to source capacity even if the source length is smaller. The bridge mutates the cloned backing to observe independence, and verifies destination statistics identity.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,542 rows, including 542 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and nineteen literal Lean rows compared both arena offset profiles and rejected their altered observations. Native amd64 did not run on this host.
