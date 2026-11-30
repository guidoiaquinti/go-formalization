# Independent review of `archive/zip.Reader.openLookup`

**Verdict: FAITHFUL**

Evidence SHA-256: `01059e6a11d72724badba968440ae958123bd626d2ec7e94ad0a3e38f1055adc`

The direct overlay checks the root sentinel and the exact index entry address. Native also tests accepting the stored trailing slash. The independent malformed spelling fixture rejects normalizing the raw lookup query before comparing.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 60,242 cases per declaration, including 242 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected eight altered observations. The index scope covers fresh sequential initialization.
