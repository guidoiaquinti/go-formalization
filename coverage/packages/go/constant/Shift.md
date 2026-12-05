# Independent review of `go/constant.Shift`

**Verdict: FAITHFUL**

Reviewed author commit `bd7bdba` against pinned Go 1.27.0. Unknown bypasses operator validation even at count 183. A zero count with ADD returns the original large representation, while a nonzero count yields the exact panic. A negative right shift rounds down for both small and big inputs, and the large input narrows after the shift if its result fits int64. The scoped Lean theorems passed the axiom audit.

The pinned comparison passed 5,292 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject nine incorrect observations. The scopes cover canonical integer and Unknown shifts and signed comparison inputs representable on both 32- and 64-bit hosts.

Run the [reviewer control](../../../../difftest/go/constant/integer-orders/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/integer-orders/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerOrders.lean) · [Comparison](../../../../difftest/go/constant/integer-orders/check.go)

Evidence SHA-256: `bf4e82155d548e135b48dc11ab2b73e3c4047ed27d6bf180bc38598aecb73895`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `5ba2e8307f0fc3996a6a70380e2287ecfd896ba8b7e98b700bd934434ba4fbcf`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `76b0e0f4262d695fb64ce65472263be8c902a358ab2d70c5aa11a380c7a2528b`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `967109db31b65501f70a921a47e4ed90c3aff46b63708b56e583adc606cc6e4e`.

The source returns Unknown and any zero-count integer before operator validation. The compact right shift is sign-extending; the wide path normalizes the resulting integer. Lean models the negative quotient by rounding down.

The current replay passed 5,292 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls distinguish truncating negative shifts, wrapping overflow, and validating zero shifts too early.

Previous fingerprint `1de18817d8c6422e369fff50f0453c1038c41cf822ec727aeb07c07a938b7a2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99b496aee4dc178f5a7a58b7dc30e8afba1e7eb40e581c8da486942539d5fc47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c5260885744b2fbfdb71788b58df2129caa703581439a6251dc1bae8e544a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91efa14b7ee3433823a074321132943711cea2ab292227b259803fdb5edaf742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74db5c930d771b410b6721698d936b09d3ffa00759b7dcc0bcb2e3a339e26a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6796ee12dd5ea27f775afcad98d551d8cc11e2cdfc808bb5ca1ebbcc28b486d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b883b6d5ffbcb0a3dd5df16afa3665aad4fe0852e7cfb12a4851124e3c4d11a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d81c7276541e63284eb5475ae2e533d3637494bf01a7a727dbe93a3f022bf3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3675d1329bf8a8b42c40e55d53ff3d71b70f7019f07b1e7e4d57b03295c92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `029ba84c1f4dca263763c8c42b98faa0b03880e02ebccee17758aede32d7c8b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c47648e9c7dffcd6fff776fa8537993f7dfad5ebeb1eab89335660bdc90d13d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c2c386467944fbdc189bbb69bd332e9d613b5d266272560d0b607ccf8dbb32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bdb3c70e4304850d590da690b2e074d003183d42dab838c7f055a71a01de181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9992662c1ac32d426d33244e8657f51a0fcf0cbbc40d186efccea05d9e90d736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6f87dce978b07bd45a3636c59259d3d94431c11b2a29fb3c4fc3e9d30bd7bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2d62eca1a3768caec51e898fdc2f1ed0f6bea774b52cab69fef608ca0dc75d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300b047f3087e17829f6070d2b4c3f388a1ed4a8c2a40b2b6a45e040650211aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1bdf86cdfc9f829881b08c9a250a5c1b3e24af9a3b22e1edbe9f9143deca59c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a56c7d3f77cb1306df15b08be955c9d604cd08aec74bf250578221d276166f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
