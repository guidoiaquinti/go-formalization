# Independent review of `go/constant.UnaryOp`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Unary.lean) · [Comparison](../../../../difftest/go/constant/unary/check.go)

Evidence SHA-256: `527a2bb19dd79db8dab283ca5e6bed308344abdaf81500d784fddeeb03546545`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0dca7ff3c1afcf9fc6f7f8b03cd6a3632c453767bd876f2c2e567dced4ebc41b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e5c2bf7af817e247663c098b2d8e9cff385517691b336195a2dbc8a05cf2506d`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `4dc901adbf854b08f1b88877ac7e34407281c253e705cc3a3cb9ec6d0e9d4c6e`.

I compared the plus, minus, complement and logical-not branches with the model under the bounded carrier scope. The model handles the MinInt64 promotion, precision masks, and infinity becoming Unknown on float negation. The native overlay checks invalid-operation panic class.

The current replay passed 4,800 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. The control rejects eleven altered outcomes on eleven fixed fixtures.

Previous fingerprint `44eeee2f89503bd0b63c74126d141403da0cd91913f994358792ed69a52d0bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633fb4dc19ff91a73ee7994e24990a5caf4d58f6ca02067d32bfb2e15a51a869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b6e336326a3dcf5ee7960b543a9d37c88aecd6b4e5d0d1f9c80910ece31f865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5cfc55cf85c2af614a07d33bb4e1a9753dd23a06e98774ff33ecf10ebe887e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4456cf7bb08f8cb52410666deb97cd582fdb5a370752765fea81f8a04eeb133b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8623046a1777aea0a3ad1afdd2b97c2dbe70b4ffa84fad9a066386879142216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93874e237e2ee3e259116710e370c9cad9c3e9296d371661f31ebdfd70cf917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8fbebae14ecc2b7bdfa5c4ab4d746d893060471665554005d5c6b242102320b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b62f6a9bd2d93804da7539d935a8f0d3959df0907ed09b7660d18073ec40679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0781e57f4f857e5ac0e6c90e82024ad1e73ca5c63f9157514065951f69705220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0be1eade4b931c85dcc800d747f4a151fe9cd12159f23e47803644cba82ca6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c20ef9391f264a0b065ff1ada284460307f5dffda66d5e96270c8c8480d161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5deb7631c4a5ff19cb54dcaa8e48ea1517d4a3630dc08c5612442f1fb50c180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a299a3be3402d99d56cbe101fa489f50d308d9f25f41603f6668cab49e37e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955841369460a24baa78c5e01e379b382c285ae8ccbcbe75b2745e4277e3260d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e84413c58b31ebea60c5b7e14670f9f9c4a324b99d0fef1559702aaddfb42f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b009b9effca7245aec8446f4a3897c5553aadf76c07802a2561412a7d7c8da22`.

Evaluates unary plus, numeric negation, integer complement with optional precision, and boolean logical not. Observes Unknown propagation, value representation and invalid-operation panic. I checked the pinned dispatch for known and Unknown operands, including invalid operators. Integer negation and complement canonicalize the carrier after arbitrary-precision arithmetic. Positive precision keeps only the low bits of the complement. Negating a float infinity produces Unknown, which propagates from a component of a complex result.

Pinned Go 1.27.0 and compiled Lean agree on 4,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent literal fixtures exercise minimum signed integer negation, unbounded and 65-bit masks, identity under plus for negative infinity, float and rational complex negation, and the difference between invalid operand and invalid operator panic cases. All eleven altered observations were rejected. The claim covers canonical integer carriers and the registered finite numeric and one-level complex profiles. Signed-zero preservation, heap identity, floating rounding and panic text are outside the verified scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/unary/review
```

Previous evidence digest: `fe5f55ecd49e0cc63603673d239fd1da45a1100f055585f5c33f687f18b35d03`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
