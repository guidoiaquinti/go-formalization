# Independent review of `math/big.stackInner.free`

**Verdict: FAITHFUL**

Evidence SHA-256: `ced35510360cf4fa6b1584fea060f9ce4034c08887bfa215b2c055033664f332`

Release zeros the used length and puts the same inner in the pool. The native control preserves its backing pointer and capacity.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
