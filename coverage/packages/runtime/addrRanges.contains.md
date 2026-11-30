# Independent review of `runtime.addrRanges.contains`

**Verdict: FAITHFUL**

Evidence SHA-256: `31d88204eda6b24858e07cb1a5651cdc889fdc33b95c0371c2e7b9cb4cf66d1c`

Exact bases and interior addresses hit; the last byte is included and the limit excluded. Empty and gap queries are false.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and twenty literal Lean rows (both arena offsets) rejected 120 altered field combinations. The amd64 offset has no native replay on this host.
