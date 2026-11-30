# Independent review of `math/big.nat.expNNMontgomeryEven`

**Verdict: FAITHFUL**

Evidence SHA-256: `b805cff158265b13523332d5d7f0b83a81012fc469c3bcb2e218dbeafbaf371b`

Direct even-modulus fixtures check CRT reconstruction for two nontrivial odd factors and trailing-zero counts on opposite sides of a native word boundary. One base spans more words than the modulus. Literal modular residues check the returned numeric result with a disjoint destination.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,992 rows, including 992 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven independent literal Go and Lean observations rejected eleven altered results.
