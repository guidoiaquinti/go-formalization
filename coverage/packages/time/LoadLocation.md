# Independent review of `time.LoadLocation`

**Verdict: FAITHFUL**

Evidence SHA-256: `95beb16656f90ab23444da6015c75c40de3fcd69e43f895c6856d360e647aea2`

The reserved Local and invalid spelling guards precede I/O. The environment result wins on successful parsing. On parse failure, the inner error loses scope and the outer read error is still nil, so fallback determines the failure. A prior environment I/O error survives a failing fallback but yields to a fallback success. The fixed controls distinguish these cases.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
