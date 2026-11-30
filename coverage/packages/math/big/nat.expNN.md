# Independent review of `math/big.nat.expNN`

**Verdict: FAITHFUL**

Evidence SHA-256: `254be90677bc9b59a1b018911c1ba2d6fbfd3360a00f480d69be3c1b300088ed`

The unit modulus shortcut precedes the zero exponent and base shortcuts. A normal exponent-one row reduces a larger base, and a positive unmodulated row checks full powering. Independent three-word exponent cases cover an odd, a power-of-two and a mixed even modulus through both scanner selections. The native oracle also runs with the receiver exactly aliasing base or exponent. The scope observes the numeric result on canonical inputs.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,992 rows, including 992 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven independent literal Go and Lean observations rejected eleven altered results.
