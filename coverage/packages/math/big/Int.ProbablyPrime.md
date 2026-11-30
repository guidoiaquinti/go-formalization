# Independent review of `math/big.Int.ProbablyPrime`

**Verdict: FAITHFUL**

Evidence SHA-256: `03df68f83b7253661c01c60b907e8e809a90c99fcc20de03dc5fa60e49c4d9ea`

Negative repetitions panic before input-sign rejection, and small values and trial-divisible composites are settled before round-count overflow can affect them. The native MaxInt literal 10877 is accepted after the round count wraps and the Lucas test passes; zero rounds gives false because it still runs the forced base-two check. Prime and signed-input literals exercise the remaining initial filters.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 127,196 rows, including 7,196 boundaries and 120,000 sampled rows at seeds 17, 2718 and 65537. Nineteen independent literal Go and Lean observations rejected nineteen altered results.
