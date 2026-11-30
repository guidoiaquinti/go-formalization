# Independent review of `encoding/json/internal/jsonwire.isInvalidUTF8`

**Verdict: FAITHFUL**

Evidence SHA-256: `2016dd98ab499c8f01de19f9b24afb868196c45817f5806d6bd90eea96e08264`

A decoded replacement code point marks invalid input only with width one. Independent literals distinguish invalid single bytes, genuine width-three replacement, and nonreplacement code points.

Pinned Go 1.27.0 darwin/arm64 and Lean passed 4,232 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Ten independent literal controls rejected ten altered outcomes across the suite.
