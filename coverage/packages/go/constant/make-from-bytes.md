# Independent review of `go/constant.MakeFromBytes`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:756–780`. Interprets raw bytes as an unsigned little-endian magnitude and then compacts when possible. The native differential mutates the input after construction to verify ownership.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Using big-endian input changed four fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `19b4b7141acfadc6b28ffbfc8feb4b22eb7595d22a9f488f04228baa9fa2bc65`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `3850172552d4a4ab0b3c078e3a454395af0f031e40daeb991bf43adbc843cb35`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d446af842e1dfe055e6350ea5ffdc866c0f67037179874b41a8d11d4d2ef3402`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `3d21e914f3964f0aefe9f7215f1a3f3f9ee2851702ab92a452e03f9752dd6565`.

Go packs little-endian input into native words and chooses the integer representation. Lean accumulates the same base-256 value and proves the empty input case.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Interpreting the input as big-endian changed four controls.

Previous fingerprint `ccf960cd30cd62bcc5d90525ebeae3ed3177b4092302342d85cf2fdea022e9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2c13f12f101a0a4c38b76e342c918b40fe50506b0cfce88b0de904296561d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdd8f0ab31f119c494b10832d0434d2a01b6996361a44608b465f00fff1cf730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f5f93bfb5b82dd67e03b2fa5ff39e558f68608d01c602993d648322a1024b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00cff47111cf0529773d26924550a0994acfd1d8a79a733749543f073d9339bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1f5c5bd1795e952c2088bdb69a5135a9646c0806340c90eeeb9252bf65b0e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a9d511b5cfcbb33773238731ff2c9e9ce6eef165dba0ed008a47b2fb3a5abc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de883fdd9f5543e67063050a72549cd55871e175b86cbd702ba7a8d6cca6eddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969a443c90065bb296c0845e747898d7f9bc2f33f9dac5b36fd432cdd7fd3691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1503264cfd5f32b56cf6753fa74ab641845d3236c38f89aa117f15592baff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa08d0e5fd1297052e97f79985fd3c6a42fb65f6289582c5a4f5bebdefa1a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a6c3b81913591219209add0f4618ba5a76c9b0bcdcc07f7f233fd56ac15f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `146d86bd47aa136f81c619ecc55a74d06bcb4d83f10acb0d517f9154163020f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b411e695d4aec4c62530d04e2bb381dd7759a9f334a0192d7695fc5bb870c96f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7666ac34024d05c045c35a377f2e78d619588d905d393c96d9f4757ee76c3062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebf91616ca2a7d3c5e21d03fd99999bfa070fabf4c1b14badf331cced228224b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29223ea29ef86970faa53155eb97186524d806c6dc1f72f4e7737bee7da77a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27939861db2f23adf32a84ff877acd1fe14eb327cac2701ce27e28480339a90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2095ee569cf854942a84df4075961ebf98a6e91c088cff9282fe99601c8efe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6014d320ae5704fbe38d2debd151e7f8168dc7f001595132e729b1790f5368b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdf8a452f92a9f37cf231f4f6f0fd4843042a356a128b380e99cd6308e5f003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e20c2833542fb58cecd2b1efa8998c119fc32b2625e0fe34d7796d1cb24cef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab066fe428898d199206faba81d9cf9a8e2a7c9feb1f9b60692070cc042ba661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248be0464961c9c0c754b8a1548acf09cbc1af711971fc6acea9b5ead0902808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `900b62c22c1e649da9d42071109b3dae89c98024b1ad6f1d342e61e23921c34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273814a85063412c41e1571d8fcface0b7c03d25f52e182b93227a8b4598d310`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
