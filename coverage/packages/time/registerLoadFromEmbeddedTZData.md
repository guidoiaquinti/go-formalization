# Independent review of `time.registerLoadFromEmbeddedTZData`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLoader.lean) · [Comparison](../../../difftest/time/zone-loader/check.go)

Evidence SHA-256: `14f18e5b77c64d5e9e4ee900a045dba6fbd7307a310b28ee5e37ae7b6eea89ab`

Registration replaces the global callback without invoking the old or new one. The independent nil and nonnil fixtures reject keeping the installed callback. The direct harness checks the currently registered function by invoking it with the exact fixture name and comparing returned text and error identity.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
