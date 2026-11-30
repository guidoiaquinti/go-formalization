# Independent review of `math/big.nat.subMod2N`

**Verdict: FAITHFUL**

Evidence SHA-256: `4e22c8bdea85c4e2a8830bcea32836ef52c6d0ea7e37a588ed2bed196031c4c4`

Reviewed pinned Go 1.27.0 `src/math/big/nat.go:1134`. For separately backed canonical operands, Go truncates both before ordering the values. The nonnegative branch subtracts directly. The negative branch complements a width-masked reversed difference and adds one, giving the normalized residue. The native fixture checks disjoint, receiver-equals-x and receiver-equals-y calls and verifies the other operand remains unchanged. The alias-aware model also covers a single slice used for both inputs and the receiver. The first truncation can mask the last word to zero and shrink its own slice, leaving the second view with a stale length. This yields the modulus at widths 1 and 65 on darwin/arm64. The same inputs with a disjoint receiver return zero. Fixed cases also cover a surviving top word, full-word widths and an input longer than the truncation window. Partial overlaps and separately formed slice headers over shared backing are outside scope. The sole production caller at nat.go:833 uses separately computed residues and aliases the destination only with its left operand.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/math/big/mod2` compared 1,216 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/math/big/mod2/review` passed eleven independent exact comparisons and rejected eleven altered outcomes. Its additional native fixtures check the dirty-receiver and shared-input cases. Capacity and unused backing words are outside scope. [Independent control](../../../../difftest/math/big/mod2/review/main.go)
