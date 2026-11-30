# Independent review of `math/big.Float.pow5`

**Verdict: FAITHFUL**

Reviewed author commit `36a4640` against pinned Go 1.27.0. The table path rounds the selected integer to the receiver precision. Beyond the table, the source first rounds the power at index 27, then updates the receiver for each set exponent bit. It independently squares the factor at 64 additional bits in nearest-even mode. The recorded accuracy describes the final operation. At exponent 29 and precision two, independent literals distinguish the staged value and accuracy from a single rounding of the exact power.

Pinned Go and Lean agreed on 4,560 fixed and 60,000 sampled rows on darwin/arm64 using seeds 17, 2718 and 65537. Ten independent literals reject nine incorrect observations involving default precision, receiver sign, rounding, table boundaries and large staged powers. Both table theorems passed the scoped kernel audit. The scope uses exponents through 1,024, precisions through 128 and six valid modes. Exponent saturation and allocation remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/float-pow5/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-pow5/review`.
Evidence SHA-256: `c9a1b52be8e62af22d1a40b2d15a3a080dd4a82b8b0ba6eb98adebe146d39dd0`

I independently replayed 4,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `4a977bfc70f259b3e5b6118b04c7e5afbff44e1b5e34f9947235f80a85d830b8`.
