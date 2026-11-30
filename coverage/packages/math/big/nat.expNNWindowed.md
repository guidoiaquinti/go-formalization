# Independent review of `math/big.nat.expNNWindowed`

**Verdict: FAITHFUL**

Evidence SHA-256: `5f61ecaa6de1ee15b3733a822c3bb4646768ac6832f5876f5c40a72bca8536be`

The one-word exponent guard precedes the base lookup. Multiword empty base panics before the width-one shortcut. Fixed widths 65, 67 and 131 distinguish lower-only masking from retaining the active higher exponent words; checked even bases and width zero yield zero. The Lean model projects the fixed window algorithm to modular power, and native probes independently check per-call scratch restoration across both panic classes and successful window computation.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,686 rows, including 686 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight fixed Go and Lean observations rejected eight altered results. A separate native fixture checked exact scratch mark and prefix after each individual operation.
