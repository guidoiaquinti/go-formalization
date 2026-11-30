# Independent review of `runtime.addrRanges.findSucc`

**Verdict: FAITHFUL**

Evidence SHA-256: `e58599b26bc6a65c19eb06ec1a14ae7ceb780143c1d5a21b6fc415dbfd3182e2`

Literal lookups distinguish bases from limits, include gaps and outside bounds, and exercise a ten-entry list above the binary-search threshold.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and twenty literal Lean rows (both arena offsets) rejected 120 altered field combinations. The amd64 offset has no native replay on this host.
