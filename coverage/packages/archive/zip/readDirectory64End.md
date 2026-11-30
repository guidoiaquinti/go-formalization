# Independent review of `archive/zip.readDirectory64End`

**Verdict: FAITHFUL**

Evidence SHA-256: `a33069a38411eb7e7ec40886958ab711a7e9e0f8acb30a21b4aa809ee53574b7`

The helper reads 56 bytes and checks the error then the signature before touching the output. The controls distinguish exact six-field updates from comment mutation, forwarded read errors and the bad-signature result even for a nil target. A valid signature reaches the nil target panic.

The pinned Go 1.27.0 darwin/arm64 and Lean replay passed 61,379 cases across the shared three-operation suite, including 1,379 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Ten fixed controls passed and rejected eight altered observations.
