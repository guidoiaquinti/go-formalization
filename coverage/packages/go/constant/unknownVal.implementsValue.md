# Independent review of `go/constant.unknownVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The empty value returns normally when invoked through the Value interface.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `62ba8a5986a80a509d4012248181a37cabf870f521ca1eff224b461f8f12d4ff`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `f1b64c86fd7b6e34bbbd7d43b5767ae94dcc2d214f288138c49be44c1fcc726b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f7502cfc39db05d9b70d1eddb3a2bc539c36e19b64d780a99d80c43cb94578fe`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `3f267bb95b9c56fabe8770008361180d7b1dd47d03587a00e3b2257ac43aec26`.

The marker body is empty. The Go overlay checks Value membership and calls the marker on the concrete empty receiver, while Lean preserves its unit state.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A panic outcome was rejected.

Previous fingerprint `67ce53e7e1e4fba7409c96066230b18df9832447eb874c038e6fcbbfa38c9758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0654efb8097bf7e4d94809727048eb47dade69cbb8ad22c9085a259ca971a847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5377fd3d16070d9a441983f657381474aeba22ee9e545af8d2fcbc4beed5a163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c856f47ce5022180a970dde811be980d42d8757d38ae45302bc903b2d304c938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480f1eaa6eef7851f831c8aa1b9144b53605e3d8a2d1b16f1934bf78137ece3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e6edabb7023827c6cddab0e6d788185ed8bb32135e92ef30170703fb9c8b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d55debbf2e4774c75b9556dbb97723a7b510c930759cbaaa92c5b63f690e9ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ce38adc3b817ff6cac90743388804369b86f5945dde11602f32bcb8786178a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9dd5999b5e18373421a5e0494e0f46364cae6eb20942fb0bec2f4e24146567c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `079a53766d0d2db019681d275159905b50db5e31b4050c0fb9cd4924deabebf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9ae6fa7545ff120690d7f3c4c8c7d5067bc494514821250292647dd1bb72a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8aa5df9738e38479ee8d65977d14e2eb9eaa8395c4f2d1b52f0f4577ab1422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c94618732bf484169656a92d0b3e14980d9e4ff4a33738c4c1254b0e3d313f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc5c48aa0d3dadca74b0becc659ca0e4d6cf17f7a81c4b7916cd054709363a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `053ecd51a02aa9477bbb8823036a0c02f91ee2a215f33ecfed3ece3578a2a532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac0d3ba21a2631567f6a168be33dad5583ca652bf68ff4b6389893f720a77a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e080f4579e47ff15a3d1edda819048060bf2b7ae4f2911d93b49e0fc1ca6b453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0dc3c3a81dfe7279a6571616f518fd5f89ecbda5618ace7297ba88088e13ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f1e49c79c2df014d4456bdefe263f964e3018067273fdf8f12563a4a893313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8487446fffcf0373a6945316a00afc8847873e76393093ddd3be4a133e32d460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7659f26a132d0fe99c1a3806ce3bf253b65895b094b9b4619360c69e464ece05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35c155e290baf112d837a1ea269a64958684235e3605e38ef457a5419d0016b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
