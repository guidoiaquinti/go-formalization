# Independent review of `go/constant.Num`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. Controls distinguish compact signed minimum from positive 2^63 and preserve even a synthetic big-integer zero as an integer representation. The native observer also checks original big-integer pointer identity.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `1987f8b8b3f4a470691b383a323e3c620648d5d30eb2792e6e387099ea450eee`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `79ffebe402ae6a6d23a978aa2ea373ea34515677467ff1ddbef3209da753ebb2`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f32704dd54bcc7f290babbb4535d1001c63ef61d2d32ca20b7cdf3d21728f5fd`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `02eeab2f14f648511e33dce42a2e904b577a10c650c196c356c34df5f9d0a38b`.

The source preserves an integer value and otherwise uses the rational numerator, after bounded float conversion when applicable. The model also handles unavailable parts and wrong-kind failure.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Changing the compact boundary or extracting a number from an unavailable fraction failed the controls.

Previous fingerprint `dbf980180504db0ad973105e733d631781ccf3afbf8c29d9cc74c2d3f26ba36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c36cab61a66fef00dd4d4d200e649f36d80b7bf118eeb4ac29406c9535d31a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9b314d48cef388ca26b09d209a73faa5aebbb179649341610a0ebf47ac0339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f1b6cf14d8250158ce1f41cd07e5ccafaf497d3222694e9febae5475835c4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06db71185baa1ffc8d24085ea4a681665bfd7e6200905586518f119b969329d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4e144ef1eee5d0bbbac0d37bad02f119b65cd4eda19aa9eb70691db74139e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c9f8e439873c753e29c1328b18d92db6f891889971745ead5e9df04b6f3d88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59bcc2b7e3d81918490caf5890aabcb3d85052a9ef5825730835367005b0562d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30217a9acad2d4499c512ac126a6e5a4ebbcfaf05bd748fb197295bbdf0d34e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b99b61e5220912c3f2344f5cf7934377d0871786c08006e6f5683802707039a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab051ba6c99e0818dd53960bd1f8946237bcd0396589a75f07311fdb16cac4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37161bfb9e994e02611f89b4cf3f99a76cf4eae05a2e2476dab6ff258072f6aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f3ecbbf91805cc8fbae453a612825d902b4d3c66bfcd4a08e1e05fc683ebf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f90f42a1f4039b9a0ce24fd134305512e98ff31023e5e22f613824c31ecc1d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be183fef5163d81b33a127fc933d7d66ff956e2f8b294a033367d1c8c5490b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5d92f50bdc9fd625517afdb90778aae32a2ae67e49b54af7fe96b22ceef069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `560b1911eab7cea828141d2e8eef64ea516ec0f7e0d66ddc8ea468c28b216e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a74dbc48ad10b71985310f6dd2f33d728bde4f9c48e255d524e2e4887f0dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580a95a55c2546f6743234e5ba9129c6a0c58f047301f5b97eec6004ee174df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `939a22de050184ad205e24aac1ef90816670b1fdcb942b3a69b8baa1a3b756c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4983743333bd3514f0a88d7fe0d3c433ab938dd125f3bec9024dc6e046df370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0abb69181c35b82c431bc0cc84c7af7aa4517d07cf839ae0832d15ffa39c34d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45fb63f14a5c8177313ca6251b8f6dfc353d0a5e9b85a02b47140a5ed8645ffa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
