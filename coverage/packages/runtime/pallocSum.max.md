# Independent review of `runtime.pallocSum.max`

**Verdict: FAITHFUL**

Evidence SHA-256: `c8e30bde703b7242f703498a52f870d550acf8adb867024fa121c29e1f5a557e`

Bit 21 alone decodes to one in the middle field. The all-fields word decodes to the 21-bit mask, and a tagged word overrides the middle payload.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,728 rows, including 1,728 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows compared all 49 field observations and rejected their single-bit alternatives. The runtime oracle requires the native 21-bit profile.
