# Independent review of `go/types._TypeSet.all`

**Verdict: FAITHFUL**

Evidence SHA-256: `8d50aa47140abd70618c93e3ef8bde166ce9a1279687e9520dde1f46b8be1251`

The fixed tilde and ordinary terms share an original alias pointer but present different resolved values, and later terms are skipped after rejection.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 2,085 exhaustive finite fixture rows. Five fixed reviewer fixtures rejected nine altered observations. The model uses already-computed ordered type-set views and callback traces.
