# Independent review of `runtime.pallocSum.end`

**Verdict: FAITHFUL**

Evidence SHA-256: `d44f1e4d4ddc92b9456afd8fa7b3387d1d7d01b1ce0d0643cba900ef9eadd85e`

Bit 42 alone decodes to one in the high count. The field can hold 2097151 without setting bit 63, while arbitrary sentinel-tagged words return 2097152.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,728 rows, including 1,728 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows compared all 49 field observations and rejected their single-bit alternatives. The runtime oracle requires the native 21-bit profile.
