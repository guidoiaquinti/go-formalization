# Independent review of `time.registerLoadFromEmbeddedTZData`

**Verdict: FAITHFUL**

Evidence SHA-256: `d7a8497e6c7cdf33120ad95f90591273a0f7d3c41e3deaac3b50d7fef191f28c`

Registration replaces the global callback without invoking the old or new one. The independent nil and nonnil fixtures reject keeping the installed callback. The direct harness checks the currently registered function by invoking it with the exact fixture name and comparing returned text and error identity.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,290 shared cases, including 1,290 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Twelve fixed controls rejected twelve altered observations. The scope uses serial fixture source outcomes.
