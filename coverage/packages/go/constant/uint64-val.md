# Independent review of `go/constant.Uint64Val`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:521–532`. Returns the compact word with an exactness flag from its sign. The pinned big-integer route yields the low bits of its unsigned magnitude even when the value is negative.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Using the signed low word for negative large magnitudes changed one fixture. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `fa6038bb8bc9f78f47ba229be6f5ce11ce40028f181513a3449d7c3dafdc3462`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `d8a27ac8fb25924f3af72917188ef940b417170a5615c7e8dceaa46a71686e8f`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `ae4adc9671e0d2177087ed24b30f4447ac9ffab21b3d4fc3e8a56e717e821f8f`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `d2709e9675288fa8e688ce69e639946096d474dce1dba2cc050d99b6258d8be8`.

The compact signed value converts to a word with exactness determined by its sign. A large value returns the magnitude low word and uses IsUint64 for exactness. The native check distinguishes these low-word paths.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Using signed low-word conversion for large negative values changed one control.

Previous fingerprint `8e98f67b60da523b2cb1457fac2f85ad60360d937cdf5bdfda441c892951b34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf8396026c1a72bda1baa7acb4b5d1dc5fda9c4c6eef358e85e87015036fb7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a15a208ecc3250eecd273a0cbafb1fc70db497c412572e25e2bf14d06d543cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca8fc6693a2da95202785ebbedc690cbdf71af6ef43f86d30c3a41a7b13dd2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `182acbbf2c516fbeef91e1d4eec72001b701600bee4f2d4c6573dbae1329df13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e718e890a353387afc443ff446ba07848b716d5500dadd432f1172299dabac55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312b700496edcae728478fe7360b105ed72e0d8d8fb9d826843a61b05ba66cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aed6a0fb8f4458d887660f52089ba0a46f95baeb0932fcf70398178ea8e8817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e64dd66186ae3f898d73e96b8c7c53ce7a118d23a1a61a9a05b514541e9b860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac5ecc7c29a28511d45bb13c9c362e7888ae05e83cb889e1456eaf108f67736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72de05b25cf9ef2209f7c101ac725f4245110e941e1dc5977aa9829fb1a0e768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d72c15b2bd9b7e2dad1ea150ccbc52391ff2a5d9adcfb050f6957a74267707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01767c0bc2b0c7c6e1fc6a5b311284b563459c331b572d193ee54e3911a0ef66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b97b4b4e5a156fb53b7e47748a18c54cbf8133988f445914551aef5ec672b052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1976f3b8d68e19d3b9510c374d75c42364cf162aadab09bc72790225e5dd85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038075cb30a3552833fddc8fa8b97893daab798056b6b74220aef2f20ab248ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e2ed02fcacd893000648add686065dd3dfeb6eb85030562b557d9ae098d96f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69e0d17f0b9266af5164d9e51584abc1dccf0c541993c10ae6ee9d40a73a150d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad3825961b0211966e87e50b0039338ea9655dd5d235e64244afd59bb1ebb50a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300bd470ad303fbc5a2aaf8aab61e9d062e81b6f5b40bdecfdaecf0bfbdc3183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db11969aed122a6d03c5084d3d205d8a4f573c3dc9c7d125f43c193f4d728a56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83013c4c2268c828e7bdc04f88f704aca73e1a4a55e4f3dcfb14466ff3b11f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0199ab8459e1bf6bcec1251783f449353e76d0775133cf3dc44fb5ecbce5dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f001b921c5f073d612ad85c5a4858a186670bb71afcebc6e2700031066eaba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0dcbf07055cf66d86dba203c5e5c7a4b72264afc4c9423e755c137ae7a1de7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb6b3adc0bc8b4e90af5c9616635e340dbb24c6f83ad7c23bd2c1ec4362dc75`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
