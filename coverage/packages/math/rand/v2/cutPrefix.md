# Independent review of `math/rand/v2.cutPrefix`

**Verdict: FAITHFUL**

Evidence SHA-256: `f902ed9409c4547a49ee22a95684e6a8bcea7c0a8335dc6af95a0d9f59135695`

The pinned function tests the prefix length and compares the exact bytes before either returning the original slice or taking its suffix. The Lean slice descriptor captures nilness and remaining capacity. The reviewer test mutates the returned suffix and confirms it shares the original backing, then checks that a mismatch preserves the original starting address. A same-capacity copied suffix fails the mutation observation.

The targeted Lean build, independent control and replay of 61,028 Go 1.27.0 darwin/arm64 observations passed. Random seeds were 17, 2718 and 65537.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
