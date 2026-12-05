# Independent review of `go/constant.smallFloat64`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. The binary64 exponent lies wholly within the guard. The control rejects accepting negative infinity or rejecting a NaN payload.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `519c05344728efe66610bd00e396393e35f0a04cc38ec71d2245b8a5a83a540d`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ea87f7ca6e9ee74b0d15059d221c2d468eb8239cd1c798c4cc05d8085a17f9bb`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d43abb2bd727186a10385bcd4c1ba611f5a09dd1cf62e36c11f366079c8adf4a`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `05dadd303b63cc14d4f61fbdc818641771cc0ab0956490fefd27a87a5e7c2a90`.

The source excludes infinity before comparing the Frexp exponent with its fixed interval. All finite exponents fit. For NaN, Frexp returns exponent zero. The Lean model distinguishes infinity from NaN through the fraction field.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Both treating infinity as small and excluding NaN failed the controls.

Previous fingerprint `7c3608586f3aee244f22ec72ecce8a4eefa5c994a492885ec5b3d7f492e5ab98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8a6722ee5ea96d513da7b801db0aa26e65a7300890da438dfcfa8ac12357e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f02e01bf220e2acfb4daf0142af8c288cc606389024580ac849f7360d7d6c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800877ab5261815566ed0dc3d2e99801d6bdee88084f111b1e2e66bab008c558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71d79ec084f06a1220068688fd1ae854c0a816276807c704c1fb6314cad2e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bb503382a5dc760472ced55bd8dc2e42ef6e00d9ed456d8f1ce84cca105d364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f63822b56c6e4d064fe733ac0e307ea039afde866aca4de46602d61294b077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45eac22fdf94cffadcab33200767a8301b2c7d59a25d5de9a279ecb47c9c497f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75d25112afd931bb2c872b252251b18081707b73451c550f6485b51474436562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aee060267a5171546b4556f7c1aaaac25d9d8c726e0ca50e5e598c1db00d677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85dc2a587c772cde20ecd6fc0950e817bf92f4c67cda7fddc4486c0109deb870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302d72f59e1c828c6c540214a97992c23f32a49af1ba751cceb2b7bd3d9ad98d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12127afc20e0ad25ccdac19851e959140ad10551ed0f8411211fdf126f183e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39b9db22b57683553019773b6c60b8352a96fcfc309d5dd04b9e2abf81703e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3a60de59661c4823c5f39fd2da5cac5896fa322a761ae20a54326c14a5999d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d38edc654f9bc2fc12189757249b09554511954e46ecff061f25ca65b5ff100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35880993209a980293e6d19c43fec251c715d66c78f6e4a8d02b3da2466241a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf39c7e92410a361fd94e55734761b7bd21467afaa336a0ffa0cac9506b434f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7719cd171d47565744cf414a3703ee38d32f0cfeda801dfe24733fa4bf9d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc762b34d1a6d94fa582d78b478aa7a5872ca39b440ae66b9c3fb04be4683d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3a3aa88866014260f97ca999f347a81c2cda1c3039449047019ff0942509e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b391419507c36994db719838ece15b69eff9fce85da874cee27f2a026f623f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4db99788068c2e8896859a06e87df00b69e2ee8ff9403a8c00a8ecc01566c4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
