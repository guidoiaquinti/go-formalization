# Independent review of `runtime.fandbits`

**Verdict: FAITHFUL**

Evidence SHA-256: `f3f883b0b0a4a3875460b5eaf633366c6fa3b53e71d75e8781dbc1e505da6125`

The helper intersects the exact storage words at their common width. A signed subnormal and a signaling NaN can intersect in the smallest subnormal; separate controls reject OR, flushing that intersection, and canonicalizing a signaling NaN result.

Both Go 1.27.0 darwin/arm64 named floating instantiations and Lean matched 60,400 word pairs per width and declaration, using seeds 17, 2718 and 65537. Six fixed controls rejected six altered results. The scoped axioms are propext and Quot.sound.
