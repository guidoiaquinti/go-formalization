# Independent review of `runtime.forbits`

**Verdict: FAITHFUL**

Evidence SHA-256: `1ba9bed930c9dea1f1a31d0937e53b48bb5e5d8d817c304d3bd5f0c0395969e8`

The helper chooses a 32-bit or 64-bit integer reinterpretation from the floating type width and combines each pair of bits with OR. The controls distinguish OR from XOR on overlapping payloads and from conversion that loses the sign of zero or canonicalizes NaN.

Both Go 1.27.0 darwin/arm64 named floating instantiations and Lean matched 60,400 word pairs per width and declaration, using seeds 17, 2718 and 65537. Six fixed controls rejected six altered results. The scoped axioms are propext and Quot.sound.
