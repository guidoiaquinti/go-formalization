# Independent review of `math/big.stack.restore`

**Verdict: FAITHFUL**

Evidence SHA-256: `511aaf0f6aa4ec822baec9cc2109d7660e48a6d3a451ef257fbe9282b438ecfc`

The wrapper ignores restoration while uninstalled. With storage installed it truncates to the requested mark and preserves the original backing.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
