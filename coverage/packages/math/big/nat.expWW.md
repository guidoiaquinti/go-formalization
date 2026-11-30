# Independent review of `math/big.nat.expWW`

**Verdict: FAITHFUL**

Evidence SHA-256: `4821b04cbcc99f6a850bae737fd379aea2668eb9f74d93afb53e385e46bc58d3`

The zero exponent produces one even at base zero. The remaining short paths preserve zero and one bases and an arbitrary base at exponent one. A separate multi-limb native power checks the live scratch prefix and saved mark immediately after the call.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,686 rows, including 686 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight fixed Go and Lean observations rejected eight altered results. A separate native fixture checked exact scratch mark and prefix after each individual operation.
