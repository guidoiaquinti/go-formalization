# Independent review of `math/big.Int.GobDecode`

**Verdict: FAITHFUL**

Evidence SHA-256: `fbcd843a13ba4d1c1e4061ddab28d1023b74133b4f68070990ac47e68a65e259`

A sign-only version-one input stores negative zero in the raw flag and zero in the magnitude. Nil receivers panic on empty or writable valid input and return the version error before touching the receiver when the version is unsupported. Fixed cases distinguish those paths and confirm that empty data clears existing state.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 67,683 rows, including 7,683 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven fixed Go fixtures passed on darwin/arm64, and their 22 width-specific Lean observations passed. The 32-bit cases are a Lean comparison and source review, with no native 32-bit execution.
