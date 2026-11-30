# Independent review of `math/big.nat.modInverse`

**Verdict: FAITHFUL**

Evidence SHA-256: `30ed8f9c637941d42bb01d8bce1e0fcc1d9cfef892aaa7b9ea6d11896a2f9359`

The native wrapper returns the magnitude of a successful inverse. For a noncoprime pair it dereferences the delegated nil result. At zero modulus a base of one succeeds and a base of zero instead gives the nil pointer panic.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,803 rows, including 3,803 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen independent literal Go and Lean observations rejected fourteen altered results.
