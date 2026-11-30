# Independent review of `runtime.pallocData.allocAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `6db5045f808d0e6655b9a8015e0aef1482908b1f0cd9d40df4deeaf3d675fd44`

Every output allocation word is all ones and every output scavenged word is zero across irregular independent input patterns. The checks reject retaining the prior scavenged bitmap.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent native and Lean page-wise rows rejected seven altered observations.
