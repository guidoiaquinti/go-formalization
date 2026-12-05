# Independent review of `go/constant.boolVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The literal control distinguishes the true and false observations.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `08c1ec5996f28c74804f4d755c4947f967d31b90cff94ac5b2d0cfab2a38000c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0c416e5d89157e252cc860ad581919f87b331d7238da98644ec5d68a419c93e5`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `7b98ac0c9610026a9b6056ce527c2bfd997725051b742d69e9e085e4b5477530`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `631e66262d1363d2b1a72388fd5cb82f916e37e0c2f7584a8aac569b31c2171f`.

The empty marker leaves either boolean unchanged. The native overlay verifies the method set at compile time before observing the receiver state.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A changed boolean was rejected.

Previous fingerprint `2e5dfc8f8f22cd4dbf2c8bd3e422c9a1d3c4609b5bc042d483451a801d4e28ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbe4631287236adfaed397aaf0cd686ba9ad518f99d27785e22c757d20ef110a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c3b1f553935d42dbfe9794fa86845ecf6d7b9b7587320e35cbe17fd8f1a04ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e67932c08d305009efd256d9ab1207d1d1ab2bcea08677238230c42b86a632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1bb724a3d17e95afdd0f67b273830deafed14de46efbe30e2fa887539427ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccb1478d6b187bcb8de4ea9c1fbb10b97446585530552b33ac2fd3d5e4e8f97e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc05d955eaf7ade8dafe821521b0ecd3e8e110e1ca5e6111839cd64bee9a3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e2b0ba47af94f4c14ea5ed4438467e83d59d593ab1decba3d51dec700edbdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4727b8259d8043dca265c25456e26d6a1c86cb027ed690720fbd5a25583505d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ef4ae4e754aa69ea5c8fa4e19cc8d17786b30228b6a138670d99fc453961cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46070498e572cb24e2e8693ed679f694f1345034e5d754e80654c058cbf629be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c1d0a5247ed2fdb532da3425d8e28417ec4744bc78f767589129d848879749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99b6aa7e4831e66ebd6e1047767fe64827e66c4a5556481a4731f03a2a1d9792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1bcca8c9f6c7ecf88cf1265dd10800b17d3731e6e9308e473e09508b69ce3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eff4a4ac449954e1c56065f20aa9b99507c2b1d5a3461b1a5dd0c313f58fc363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662ea5e47f403d1e94d91ed488d6c3682a47b58f0b8ce9c53f57ab00d65a241a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93001ba3eacd4d260b5a533f23b33deb63a81327c887d78ac1864bee23955a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b16894d9d858270fc0a3bb38bc89e277400fe8d9136acbdd636eae90a3033d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab430dddbd312bf6b183280726af3fb5232c2cbc38e35fe842776fda8448301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd65f54a572340be066f130c62f8ec61fdbc1b29e861da5f4961be975655213c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84180d90a992f1543ca072fe66eecb25e6d375904dfedf3867ed3c5105ea224a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9d99705085500b6693fe810feb674715975b24e3b03436efef794a405955a3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
