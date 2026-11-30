# Independent review of `math/big.stack.free`

**Verdict: FAITHFUL**

Evidence SHA-256: `c617c44616e7e81418de1519bcc35321562352dd0ed3b2b8f712b1a2990b4908`

The wrapper retains the installed pointer after releasing it into the pool and leaves an uninstalled wrapper uninstalled.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
