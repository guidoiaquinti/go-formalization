# Independent review of `math/rand/v2.ChaCha8.UnmarshalBinary`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaUnmarshal.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-unmarshal/check.go)

Evidence SHA-256: `158b9a5468db0183cb9264b86a187b047002ef14f14ed5db918ad132b06e1665`

The modeled parsing order matches the pinned wrapper and core decoder. The optional read buffer commits before validation of the core header and used-word count. The independent control checks the buffer error, the core error, the successful upper position of 124 and rejection of 125. It compares the snapshot, next word and eleven next read bytes with Lean. Restoring the original snapshot on error fails the pending-buffer observation. The claim covers initialized sequential use and the recorded stream observations.

The targeted Lean build, independent control and replay of 60,720 Go 1.27.0 darwin/arm64 observations passed. Random seeds were 17, 2718 and 65537.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
