# Independent review of `regexp/syntax.compiler.init`

**Verdict: FAITHFUL**

Evidence SHA-256: `361f0c4409c97e92e347935e014cd96249254bc9515eb5dcfbcfdb8e6ef629b1`

Initialization starts with one fail instruction at a fresh program address, two implicit capture slots, and zero start. The previously supplied program is preserved byte-for-byte under the observed fields.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
