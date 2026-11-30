# Independent review of `runtime.pallocSum.start`

**Verdict: FAITHFUL**

Evidence SHA-256: `4edf80e49b22a34ff5b85a0638823e13370130a1778973da6adfd4cb8441c014`

A raw word containing only bit zero decodes start as one. Bits at positions 21 and 42 do not affect start, and a sentinel word with unrelated low bits returns 2097152.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,728 rows, including 1,728 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows compared all 49 field observations and rejected their single-bit alternatives. The runtime oracle requires the native 21-bit profile.
