# Independent review of `archive/zip.findSignatureInBlock`

**Verdict: FAITHFUL**

Evidence SHA-256: `14ab241d324488e47989dc4b4a380ff7de0546a537b23b6d561a978c275a742b`

The backward scan resolves competing matches using the latest eligible position. When that candidate declares a truncated comment, the function immediately returns -1. The fixed pair rejects scanning forward or continuing to an earlier valid match.

The pinned Go 1.27.0 darwin/arm64 and Lean replay passed 61,379 cases across the shared three-operation suite, including 1,379 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Ten fixed controls passed and rejected eight altered observations.
