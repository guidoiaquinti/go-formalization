# Independent review of `math/big.lehmerUpdate`

**Verdict: FAITHFUL**

Evidence SHA-256: `73b54360a68f7e180171127c5813c0f05662671efe2348cc16134d69092e713b`

The alternating coefficient signs depend on the parity selector. Independent literals cover unequal signed terms, exact cancellation, zero magnitude scratch with distinct raw signs, and maximal unsigned word multiplication without signed narrowing. The native oracle observes the scratch magnitudes and raw flags separately.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 67,290 rows, including 7,290 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal Go and Lean observations rejected ten altered results.
