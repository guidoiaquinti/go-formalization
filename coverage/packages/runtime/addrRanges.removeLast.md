# Independent review of `runtime.addrRanges.removeLast`

**Verdict: FAITHFUL**

Evidence SHA-256: `f9ee549e653f3936c5ccecfacc9b37ccbc5bf6aadb72776a5ed24e42dd990006`

A zero-byte removal returns an empty suffix at the last limit and leaves the total unchanged. Exact and excessive removals drop the last range. One byte trimmed from a two-byte last range preserves its base and decrements the total by one.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and twenty literal Lean rows (both arena offsets) rejected 120 altered field combinations. The amd64 offset has no native replay on this host.
