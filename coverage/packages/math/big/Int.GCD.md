# Independent review of `math/big.Int.GCD`

**Verdict: FAITHFUL**

Evidence SHA-256: `189ed52216371183210e623d94512cab5eb64162d8e1639712aad186eb3bad5b`

Literal controls distinguish both-zero and each signed one-zero coefficient convention. A negative, scaled, consecutive Fibonacci pair beyond a thousand Euclidean steps checks the exact coefficient pair via Cassini's identity. The native oracle invokes each literal with four coefficient destination selections, checks receiver identity and preserves disjoint inputs.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 59,648 rows, including 461 boundaries and 59,187 sampled rows at seeds 17, 2718 and 65537. Nine independent literal Go and Lean observations rejected nine altered results.
