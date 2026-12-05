# Independent review of `go/constant.smallFloat`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. The strict bounds are independently exercised at both endpoints and immediately inside the negative bound. Signed zero and infinity are part of the initialized input domain.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `d669a538caded2057b13775cff60a17cfd1bde24882d3e65baca91e59af7cbad`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `379d651923531cc40267277bb243e413343a35d8a102db7c4f5b248e9cc98d0e`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `0ade327cf0fee616fb073c4e51472afb98f2d952e43a17483579a0c113efd323`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `9420637d199dffb447ae4ecbe332d5a6c831101712fb794716af2bd9ad949df4`.

The source excludes infinity and compares MantExp against strict lower and upper endpoints. Lean represents the exponent and special classes. The overlay covers both signed zero and infinity profiles.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Admitting out-of-interval values failed two controls.

Previous fingerprint `e440be0937a0354c471373732ae0e183a85408d35fd96efacd7180a4066efad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f052f1b8fb3717fe04e3c106fc66da0d5b2428836fb4841a435c7285b1226261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec128455d7e84fe19abc1fccc837bde2caee8d1f0ba0197e8f6109adf1d6346b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7b2010a717d06ba9cae8eb4f682788ce6ce15c46b7b4d09f92012089ef27fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `225e5c08209d92527f0fbaedcc9b3262fc8a278205bd37b4799ed261ee8e230a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a54dfe41ffb9bad0130f7f68bcb85dd460e148f1a08e6f7c798b13a001c583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5448b78a689e52ff3005f1d12b1368c3cd57e5fde6017cbc7ca563d794169868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9012aa7fa853f0a4060a005f50e0d07fb86d51f1cfce8cb082c118cb142dadb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a57eabd4e6361d8510b5161e5cd2babe81009f5cb3f73f3797b40107facec5b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0626348595b58bdf2162ce402635f78c2966258ab1e5f78b4475178cf6658b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c30462d44c62cacff308088c8ddcbed1f0365a1202fac28cdeebd6530d5ec5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44082680f9971ac235e71fa46770716b4dd7d0ba0702ed9916d9b594d619ee86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdd5fd08bff07469d1c4b21c577dfd2afb78f62195fe53e142346bbd8eae76c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf39f8094d3e79de07288a1e4ee32b22b606083f96c63d08cd51494621e6839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aab7c74917690596334e03eb86c39de553ea160ec1deb18a6aaf512c7b39a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9c08610a0d69a1b735a719333cf287c8c3d95f479d7c905af64869dafcfd1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae3dee0f05fb95db6b4d8e66eca07d513a84846f7e179a8decf0855873cca9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39bf11540ef879384f57159ae65683169fef31f57afa44545298cf2c65e958ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037ddebe2d45d5ea627b194c995fbd6dc3b1bed7eab32ee581eb3a1cbd312a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d861b810c1132522917a2187bd8d447524bea596973926944fcf37a8a75561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2bb75703f629b033afd636fddf2b646413cb41d1d8ff878ac9d8686e35dd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ab1ca22260a29aa80bd6bca968d79c3177bd6ba1d9badfa838787791b7faeef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b4f313171172537829e33fe825dd4ae166eae79d1f5d4978f1715632b3b7af`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
