# Independent review of `go/constant.MakeUint64`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:400–406`. Uses compact storage below the sign bit, and promotes the sign bit and higher words to a positive exact arbitrary-precision value.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Using compact signed storage for all words changed four fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `1ff1b9839eb699bd475a017a577c3e11dab98646ad5b3811703189b81a576e18`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `14326d33c66f25b5f4a83fb3a8e8a016925c069d332cd1547a478e77d7146d43`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a5c8caa72525e0f09a6dcb0aa880d68a0e45d97c624698c949ee2b6621f5f05a`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `c559861023fcb6aadc68c4c38d96ed326cfdc5cd3c7f59ba963e19049d00ebc0`.

The unsigned constructor keeps values below the signed limit compact and widens the rest. Lean proves the maximum-word case, and the Go overlay checks classification and the full value.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Forcing the signed compact form changed four controls.

Previous fingerprint `5489c9bf93fbd2d3ee1822c735ad00d4e4f1ae43c0232a42ce3401b54868f3a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8dbe51e6646c25aaa3b1bd710002531bfdf3d8fc39254283ce0e0378dbba37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08e7496c485b23690a13e7f6dea43f42813f876e283fa60056b104672c7c09cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd23ac7eec81187f49117b1132828c496a5f50f4476c6fd050d79d324f216038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7f8b3612c60756d12e266e08a6106d407d945aa454321c4a7d6be5c771112b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c65b942cba5cc021153b0944f7834086dc05365f5ff5a8ce6517e4bb87bf38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9fb8aa3b655e0ba1aca8759e4844cd441a5ce23303837c8fd67b8435b0fa87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4855674e8adf83f285fce7f4363954da70f785e4ce6d1a226c8565b60d9fe590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c27309c1a39aa424e5c91598123790e7f40dcc777d28185538255324264e4d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b56014173eb44018296f8a5d526683dac2d05ca2ace6d5d625a9307275999f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187d15ab6346a8fcdb39bc5bc452617f21d434089350f6116ce8d32d7125c495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b078c90e98e5cf48714b311e72a098c2bd22aa8b0925c62b101d1d6c64b70f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c370e13901f2ad057b6c8341479b1e65e4a10db40dd7b5f1f5258546b0dc59b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d649355d5b3f09383dc335c3edf99d9b00e1fe5fa8de835e33c54421839d20ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa821bb2a418a83e5bd195fcb30cc7fed82e27aad2f0ff2cfb1809edb81d4679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd0932ce75d9fdd9b05f2c81d3abc169516edc2dc368e57a53afe908318307db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb74fe76bd0f60c1a26fed82e9133f87f7a4eb02da607d29f62e0126ec4b88c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd37f976de202290a91546014f94eb6fafa1a4df826ba569b47790a7e8eec3af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbcc9179a4ab1e540f8e59c9a751bba100ae8b7b532090324f8d81320b07fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55045e55d986eb5e37fe4ffa0a8d5bbefed7022d55d4158a2ac3057c3ef258b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbd9766bfeb101b11ec692a0c14b48377d1697980338841999fb5c8a8622b7de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfd724e03de10997b258b15816184fe82b7a1397ffbdfe8b37a3214f0205356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d79d08954c7748fc79a5ab25d46a6853ba05fd220fa0844a1438794769b1cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91142358d311bbb8eb6c0ef85496adc7d359c6a26fe254842720065f76bdd0e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a2e94b5b851122bb52735ee342bc7175cb374579f63e989fcb0f6da7704620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76bc1d7359d0cacd8eca4d5a45f7e75721813d10bc9452a9f5859a6ca2398f8d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
