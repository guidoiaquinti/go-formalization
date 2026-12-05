# Independent review of `go/constant.BitLen`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:667–680`. Counts magnitude bits, including 64 for MinInt64. Unknown has length zero and the Boolean case panics.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Counting an extra sign bit changed three fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `48ba10af5e5878cbd76f55f1a62d4010a644e1462a24619b6aec54db8a254dc9`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `565422cfb9d49e89836d1a942b22a908e94c7082c7631c0d54b9501a969b2096`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `3c71a009d82c3c956ed79866d9d16e842002bd7f23677cc155fa94a8119e86c9`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `59e8aeed7b69744f8b458819c912bd7289d4aa53864a7bd0f84df76bb602680c`.

The pinned compact branch computes magnitude before counting bits; its unsigned cast handles MinInt64. The wide branch delegates to big.Int BitLen. Lean checks the same mathematical magnitude and the Unknown result.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Counting an extra sign bit changed three controls.

Previous fingerprint `95b65a6532645c2b260f121d6e0e0b704b501e497d9e2658b6e706cc35e68104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80a4fb2841c99355088dc1d4e304ade393be188f5208886cf8eb72fec66eea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d6f607e7c106255ac8d190a268989e9d5a0506fd03881b2e34979a4ca3a6a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa0ab7cacd6b09981a64dd37362dfb132c306191669589c32b92d20e5131721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd9f5f14653a9b830be7a187864a4ad842dfcad0a83c4a9a650c5312cb724d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0221468a42a286abd5a70e89d577e8b1dca3ba655a098754b2f1900d2fe91bb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23e43cfd7dd7c025b753f240563280fc22e4fb73043c00961837e49a5e21da65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c010d0d7d1a86e3c2c50b50a224bfa1ba62755f80459544a31652ea35491592b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8cfc8ce3ebf782022b815f20c8add1784e084de97b74cdbe902d6fcd603dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e7a1e21094241ff30dcffc313b82a57762e94b1ed393287a1ea60dee82004e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c6e1864fa5071dbbe63598715ca3e3b907aac811eadb65fe30ed4f6e10a8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7253cdf0bad9dd723dc975b94875b8d0d667dcee03e3533214de76348239c37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ce34fe6aee53e0687d57bc663a24adaad8f55285b2386d48da9fc915438a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5040364f0c173edaa18678f7cc26c99934297f32a1f82c9a6f0697cca2b6f035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8a1d962d28b302bdf19553fa9526fae73e65aa4951c16117c2b5d522d9e89a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de55714e6b774c75207f0fde9ddfb3c3210d3d99b97daeee3f3d1f098a7e9c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `743889b52be39ed015637bd88f8eac4ec65474790e163062d4743d562e954ffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb539bd23f684aedd7b69e06a93509ff4528434546f3c17ba0f6ba325df0fde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3a17b87b18bb9f06ec7fff47f124db072fb9a10dc1bea25afe6f87261a93fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6646b935ab6aabc4f1160013a22cddfa299e79c2f3bc98a4a1ac16cf07b33586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea66d6fbf96ed9ee7f5ebb6990a36197e4bc6f35b86ffb09bfc3587da1e0feca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be0c8bd4a1c451535976cf7af3420c5cf4bc5d82e02095c003f1fd3dc51d3fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb27d860ec391c085f897c5db12fa9d4bfbc7d40d930e8be770607ba730f82fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0c7e19eb6ee956067c450aedc8ecc98e9a02a12fd6feec296c4a8420e2b4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ed7da32d69b858471897a1017d4f0c022b18dd5c7efdb14e8d9fa0c71537c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d3297763509130efac70c98f9e56b73fe03a310d2bf46ac937b15ff80f424b1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
