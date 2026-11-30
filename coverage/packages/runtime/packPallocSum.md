# Independent review of `runtime.packPallocSum`

**Verdict: FAITHFUL**

Evidence SHA-256: `a3aed5c9cc1db57d65e3b97e06e552e9f1ca9fb0a24169eced476dbf91053564`

Distinct counts expose field order. Values above 21 bits are masked, and only an exact maximum of 2097152 selects the high-bit sentinel. Start and end do not influence that sentinel.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,728 rows, including 1,728 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows compared all 49 field observations and rejected their single-bit alternatives. The runtime oracle requires the native 21-bit profile.
