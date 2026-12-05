# Independent review of `go/constant.sub`

**Verdict: FAITHFUL**

Reviewed author commit `da4817d` against pinned Go 1.27.0. The literal controls distinguish operand order and normalization of a zero rational difference to denominator one. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 961 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject thirteen incorrect observations. The model covers normalized exact results for the registered canonical integer, bounded rational and Unknown inputs. Go's native and big-integer arithmetic paths are compared through their returned value and representation.

Run the [reviewer control](../../../../difftest/go/constant/exact-arithmetic/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/exact-arithmetic/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ExactArithmetic.lean) · [Comparison](../../../../difftest/go/constant/exact-arithmetic/check.go)

Evidence SHA-256: `22e46b5cab5babdf5053aa625cd8db58356747a4c45e542f73e316ec9f6f5e35`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `77e1cdc25e154bcff7f873e4f86d86824d01449eebd700c0273ee34aa84dbe32`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c2cca6e1dcc32c945e88f165a4840ad2bf0b2b0ab266c6f4c3f5f915f0aaef4e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `107ac7c40fdcfa358e31867e41209962ac19c3d3646bb0ca20fcf07065a0d65f`.

The wrapper selects BinaryOp SUB. Lean models exact subtraction before signed-width classification or rational reduction, preserving operand order.

The current replay passed 961 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls reject reordered or incorrectly reduced rational results.

Previous fingerprint `39a912cd104a507eb72aa5d81242121837b4e3f38ababe59dd66ee9494cd1dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd171b6eed3ccd069e77efc2c0d9dd49f89912f7fcf565b48653eae2b34f5cc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5737658b62a0ca5b4b029a935ec1c4c9221459e83694c953a918596237f33635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dd5450ddbea755fe7d74fe944637fb35f310e1bcec22c714d3dd9b5c6ef48f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51e3f38df050026cc387b101c8dd00da595e4d021cf9997b93565fb45f5d835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf6da15170d1069073db54cbf406145c6c654a4c5265ee76fed5bce882188e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb7cc2e2409d87d67b76fc8c7ce2a00a9af1835128a8c8f177d5f91b766231b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d0944a64ec570a2685ecaa909a07e2d498e44ccb7b98acc892f8a5ab188bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `739097d4ea929373d389e2e67d110cef4c7d935b6e0559aba2426fc0332025e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188f562b8592f514f118d24b4f7b90d2fd3aecea71c623ff883b7fc1a3a57152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `783838fca56808a5a7ed18e698a9e262dc0e4429776361cd7b7c71347412bbad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6a9893c414984cd7cba79a900074ec1c82b342756100b4a4c808e99a8b7e1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd61a4c90e66ba15b87302cb0e9a713eaa3c7b82d3511b2e7b37f2b9acb6414a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a4be51cca7269c3cbc0d4dbb55a49a3fd72b07114a4230475011ded726a284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e48f8ba37b13e38d0ef3842b0638738d2a90edd7c455bff91c6d649f45d2b52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1432d0528026cc35d1d3310de498bc0ab1bd94aafa33b3847c7e9994e61cd049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5181bda48c37dbcf5ee752b8a8651380e350d77f37c45679623bc4374ee015c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab15f48577acae4337d2036b976b4ddb83891b25fc2eba57ce076f02e4bbae47`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
