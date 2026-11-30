# Independent review of `runtime.addrRanges.init`

**Verdict: FAITHFUL**

Evidence SHA-256: `5b93c9fd9dd6cb6057e742fb16553b958202b8aebca166f53e256a05865dd3de`

The dirty destination starts with old statistics, entries and total bytes. The native routine replaces those with the requested statistics address, nonnil backing of capacity sixteen and the empty range list and total.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,542 rows, including 542 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and nineteen literal Lean rows compared both arena offset profiles and rejected their altered observations. Native amd64 did not run on this host.
