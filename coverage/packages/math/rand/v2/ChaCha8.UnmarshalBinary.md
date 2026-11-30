# Independent review of `math/rand/v2.ChaCha8.UnmarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `4453ea139e0714330fe7cf466f9c5d5c3e1c05a5483f782b7cd6f3360bbb83f6`

The modeled parsing order matches the pinned wrapper and core decoder. The optional read buffer commits before validation of the core header and used-word count. The independent control checks the buffer error, the core error, the successful upper position of 124 and rejection of 125. It compares the snapshot, next word and eleven next read bytes with Lean. Restoring the original snapshot on error fails the pending-buffer observation. The claim covers initialized sequential use and the recorded stream observations.

The targeted Lean build, independent control and replay of 60,720 Go 1.27.0 darwin/arm64 observations passed. Random seeds were 17, 2718 and 65537.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
