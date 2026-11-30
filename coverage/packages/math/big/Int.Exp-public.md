# Independent review of `math/big.Int.Exp`

**Verdict: FAITHFUL**

Evidence SHA-256: `14c5f1faa63ce388d56193f7d0964434289b07e070f69e19e29358a8c67b0b9c`

Direct ModInverse reports 2 for the inverse of -2 modulo 5, while pinned Exp returns 3 for exponent -1. The fixture preserves that pinned discrepancy. The fixed public cases also check modulus sign, zero modulus, receiver alias and nil return behavior.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,600 rows, including 3,600 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve fixed literal cases rejected twelve altered observations. Both slow settings and all modeled entry points are compared for each row. The independent modular inverse comparison confirms the observed discrepancy.
