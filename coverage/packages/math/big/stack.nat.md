# Independent review of `math/big.stack.nat`

**Verdict: FAITHFUL**

Evidence SHA-256: `3fcbcdac8c30f09815e2d7af73c1045f19b69eeb3ab5db2e48cca940070953cb`

Four words use local storage and the local sentinel. Five words install the exact pooled inner, keep its inactive words, use the distinct pooled sentinel and return a window with capacity five.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
