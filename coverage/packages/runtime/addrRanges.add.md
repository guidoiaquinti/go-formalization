# Independent review of `runtime.addrRanges.add`

**Verdict: FAITHFUL**

Evidence SHA-256: `78fcc93a14c103490c61d74238f4887135606e878f3c5dd3c20dc6bd9bde0bcb`

The literal matrix covers merging up, down, and both neighbors, regular insertion with room, doubling on a disjoint insertion at capacity, and adding to an empty list. It checks exact endpoints and byte totals. A zero-width range is observed in a fatal subprocess.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,542 rows, including 542 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and nineteen literal Lean rows compared both arena offset profiles and rejected their altered observations. Native amd64 did not run on this host.
