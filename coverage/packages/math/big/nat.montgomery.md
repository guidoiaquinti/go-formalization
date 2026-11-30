# Independent review of `math/big.nat.montgomery`

**Verdict: FAITHFUL**

Evidence SHA-256: `973a7c4c239dde8024bfab9a82370a2520068d7736c3860fe8aaaa2797a9f2ca`

The native word loop carries one bit across each fixed-width accumulation and subtracts the modulus only when the final carry is set. Reduced operands 9223372036854775790 and modulus 9223372036854775809 give carry-free 13835058055282163533, above the modulus. One- and two-word top-carry cases return one where discarding the carry would give zero. Other literals check an empty window, a padded modulus, arbitrary multipliers and an all-zero modulus. The native oracle runs each row with both an empty destination and a disjoint prefilled reusable destination, checking fixed output length and unchanged inputs.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,001 rows, including 4,001 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal Go and Lean observations rejected seven altered results.
