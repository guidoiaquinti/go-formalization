# Independent review of `go/constant.complexVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. Distinct signed components detect an exchange of real and imaginary values.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `93d728151d817c9ad54466a323875e1f6ba1273ba62e210d85dfb0361607dbc6`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `c687f0f24d3b6ac19246a5c85f31b135cbd8dc15c9029b39d47900564a9c33fb`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `34c0871b16eb2e0feaecb577b2e927fecab0cfb9d5dc125e8859fbd0510263d5`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `24da259c5f9092ddf9dcae7b776df4878f010c85e5187b62b8c7b15b8ea55e6a`.

The marker leaves both Value components untouched. The Go overlay checks method-set membership and the two separately sourced integer operands.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A changed imaginary component was rejected.

Previous fingerprint `36b414b55630d9edcad7a06601c7e29f90a959b833290064a47567af716cf701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48e708b54d19805ad6b0b39bd1716e1c37af6690355cc89b904763025159a229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b90a111f4c01c894b89ab376ef05cd470a157f16e33cbbf3992ffd496dbbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48f26521546b5b4877d0cdb0a7842e35ac2a4e173c29412cde992738d1ea2e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c279c50070780a93b62a8324de14c035b0973987fae4be6b28edf6582a874141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1efbc5e272a04fdb037fa6fc6a91e4072d659515fbe4ccc11e2ae280f1bf345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0487a336fc8f0c4821a81a783f3e138dd2c6eaa505f4ec13249f8b47e9d29de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308a0e96097e5942678933cdb763e3876a0d1d118962931b428d7a0697010a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c17a891600683522c948616b3cc8629b1690a9021b1179925bf7dee6a611af6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763494fcc0a8647b600d63db50d94310b52c5da6b67918e528930d5894c0647b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e44a71f80d3388fddabba1122b91d1d92105fcbb6fae6087a02f8b60ea0ff4a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283ace090bf88d9fefb38e95ef3320a867ba157ccfc432535765fab432dfec00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7cafd026b03eb2b09bfb09e531072e94e381cf3c488c6ac29327476cbd4195b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c0896d142c11801ca8f7a24eb01ddea06c331355e4cb6904d4ddb3bbcc32681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c44125e90f4e9262fc856037b8da0b85defc10f93dece44e092cfefded3d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18292b2f59cda931ec2b62a3c220cae9072a15cc7a326aa37a37465466d13e54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cefff704c87a5bd325f72d06f7096920dd0d62fb78f5525b0f62ca98106b20e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `518a2c3b48654d6c9286133156126d4e2a9f86c15104cc58c4f9a7a813c6841a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7e30544e500fa4a44b7c23b1eb8fdab1af7432d99fc713be837d17202f9423d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5e72e3aeaa9dae32d0bfbbf53bef9892e2f7b06faacebc641057f74621c09d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a19f8b2288e67554618d05eb23dabe05e0374d1305375e186cce076789fb728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a825dbdfa2934e19176772e6529ed912883b28b3079a6244ff62c458a62cb9d1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
