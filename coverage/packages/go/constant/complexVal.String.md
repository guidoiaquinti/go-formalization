# Independent review of `go/constant.complexVal.String`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. The short fixture checks spaces, component order, parentheses and the imaginary unit suffix. The long multibyte fixture supplies an ordinary component rendering distinct from its exact rendering.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `2b86c92be5a6344a15dd652834b6e8ed2318de6bbf46bbc1823f95b5456aa1f0`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `cbf8cdce4d0127d004155c7231899d55084f42f03afaf3e56d6c7028c5d9d2c4`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `6c18b1355b42748b294118e45243be959a9755682ae8233a4fcbdf4ffb6157be`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `418a097734f85d8ae3c5bab210543b3ca450f2875e5ca419fe5af5c4dc9a8a71`.

The pinned method uses ordinary component rendering and inserts the parentheses, spaces, plus sign and i suffix. Lean composes the delegated renderings in that order.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Dropping the imaginary-unit suffix failed a fixed fixture.

Previous fingerprint `a4ff681c03f281b725b439e3a6ec6d7afe2d6f0de54cc95029b07e3351fb0089`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452ba61a0d62f7cd1294f3874d5d383ed8e1ed0dd915d1b7261b8f5715e4e696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebff82dd0f797984e7e31110d90e5f91adfa00408ab5bd18b890655911bc6159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `949c1d7b689b7179a063c5013e893f34638d60c1ae44fa307a44b63a444e0af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc9dde4d15633a32a38b213ebe85ebeb031d63be89688e6e8d0272b57a78a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff55f284304b6ba558d43bd66ab6ff8f7d3c73d4148237481f5898e3d3d677c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d086c4243190d88e54e31e2da72aeddf767937979fcd1986d4fa790d8058685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12bef928dde7531960073bc9c96ffb1cfdce745924e9d91f4e6d3e0b6e021c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab3e125fcbfc96c1f06baa25bfd305402c8177b18311bcb50be7235b71c2776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a66a1492525e88643c946fad63984600b0990865cfe3c0e3d31bbbc993cdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da7fa7f5893b5e64937f1f2603b98c9679d1f2260503be69ca7dde832be03221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae6a933e8e9f16fb6eaacbbddd0ae27b43dfb271555ed9e694815cce11eb94a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7e1462dcbbb9c91a1e4c27a3586af5e6a0fc5986e0228bbfc6a91393c10d471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f6f02eecd4fc15de3223f4d4a3cb8351fbceb121847b3745c3f0ffc3c18528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d730b3360b75f654c96a3165c3a1292c4af2c03f5964db59b12213c42013602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f853bba8b327721660f63938e03d36fce04682cfe3bfe563dc1b5ca11f3100ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bbf9670413f727b1693998e7945e8fb91c4f681bf20a3a62b7a564d5610433e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c0d2652b2907cb8017d7f4b26cde7e7d5447e708de2b50f7f8cfa7bf5e8d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60dc3b6480f89e03a12c2d732fc195548479c6781e67c79920c626e76695d133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e2273d7583055dabac244cc6fe2f0ec2557efbb4376057de02e862b335b5749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `848583caed0707c0574000e7edf6052c3590700dff55adac8aab9925b429136c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a1c658b5a9140dbf43546d1da7a13d8fe02bc45c372e50f3356fe586ec7984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8917213202711d534f039c755511a68aef2172a41d15690bb23131dceb5446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2938654381849919e37a521f9de2140d0da98c5cd9761ad543bc2195bae5a9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
