# Independent review of `go/constant.MakeInt64`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:397`. Every signed word is stored as the compact int64 representation, including negative inputs and MinInt64.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Treating a negative signed word as large unsigned changed four fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `e1134d7125a574e07d9a1c3311ad135154acdab44f858acd0f4d7fed7ababb4c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `69c6686e0b243230d6cb08459ca427368f7051828516fd5530e15e4cca2a5065`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `ecd5c001acd4dd67763cf0155573aec2e7248a02f5a3dd51af1b423848b34a17`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `a5845a6bd6602c723b20867040c7a215e7ce5e9c21fa5d23fa6941b735479fd9`.

Go directly stores the input as the compact signed integer. The Lean word representation preserves the original bits, and the overlay checks the concrete form and signed value.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Interpreting a negative signed word as a large unsigned value changed four controls.

Previous fingerprint `e36f00325faf88cc29d175a8b770c61628edf41a2736bf3f95a975c18da42309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a53edd1b82dc52b24118af7ca1cb72466a16ed19a22b748eeef0cd9b090a10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `982205de283117b88c9ed48b60ddb7eed6d984237ffa4fad3184060498596665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41fa192eb8aadd985bfc92bbc719762caacf9aa1e9c448018a183a9d0be910ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92229dcb4b5a5b79ed776650a39a47249002daadd88b134aeeb44b7112c8eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5ebb6fd7d7dd70968d9161ab9958a6fccfbdac63972f0b64cf80376a1f7e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f56c4004cd164290ae6d4646131be04c6c0e072947ff4d0e36ea136ad574711a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8abbb7f0915ee091390867cd56ab245e763ae477af04e7bc19369d1d183729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d081b0fd0f58227880128000f09bad6349817bc85ed69ae7b15a610940c1da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f044765bdba3ff4bdef0970b1fad1cbe59640afb4deb2822473491eab50a2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf3eefd4737c73ed6a14dd7acb695de8a644c80519d5ae41728f93aa57b7ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ade696967b25d08f283f26a5688acbbd08d171cf9dddb3c8efc1cb58f26f0084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bbf73d801d579ca00a794bc5beee37e4d844658335eabbacbdd81a239415aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b345d50c3289edc94ffe237d4b7deca80233271ddb1f8dfc77363fcfacb4a9a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91147916c929bdd4a0bf003ed2a506ba1b2a31c239aa5b7ab354d5150737dd3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6d30e2912ced4021fce32c2db1e035c9c9cbf245e1e063e024cfca622f8b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1773f8325c5741ac66f4d543826885487816417928895fdfd235e4f899f9afbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7627f11567272dce461b8c1a36f79006d4b869879f2aa80d76873b2aa009960a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7b0b3e77e45dd4b0629fa2357db700362e87097449b0b665175312221b48a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe3b0d808ba2369b97b0127cb02f1443da769e6813da34769fc6d888ad8d3b6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482f19a1242c090f62ce5c3b0eb3984ccf9f3f7b7ffdcda65865b32338687cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef773efab6d0acf60c0f9d37b989acd9aca45346b4ecb9bbf468096621bfdcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152fabfa2c7a6955c6215fc781d85b1b561424bbbb00d433f98773ff90303c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97285bb6462ff82c987dce8a9ecf60122e31558f1030804189ff05ab763cfc1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a6b0fbab6f94145dc234641ff88398387e9b14aeba74bfc2b70f538db393a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88d0605cb4c48092290cae0908df4eee887c97de6ec693bb8a4645f4fe5b9c4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
