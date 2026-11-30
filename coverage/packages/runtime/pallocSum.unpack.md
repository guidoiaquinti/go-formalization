# Independent review of `runtime.pallocSum.unpack`

**Verdict: FAITHFUL**

Evidence SHA-256: `7f2dddaceb1d16e50a9e967f064d18274b0e7f3e6102b896b61e0d19e2b8118f`

Distinct low, middle and high payloads preserve tuple order. Both the clean and payload-bearing sentinel produce three copies of 2097152.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,728 rows, including 1,728 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows compared all 49 field observations and rejected their single-bit alternatives. The runtime oracle requires the native 21-bit profile.
