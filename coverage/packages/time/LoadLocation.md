# Independent review of `time.LoadLocation`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLoader.lean) · [Comparison](../../../difftest/time/zone-loader/check.go)

Evidence SHA-256: `a09b651aeac73bc913856ee6a0a50326fe5f7fa121f9be97d93f2d6fa6decf24`

The reserved Local and invalid spelling guards precede I/O. The environment result wins on successful parsing. On parse failure, the inner error loses scope and the outer read error is still nil, so fallback determines the failure. A prior environment I/O error survives a failing fallback but yields to a fallback success. The fixed controls distinguish these cases.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
