# Independent review of `go/constant.itor`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Copies the exact arbitrary-width integer into a fresh rational with denominator one. Native mutates the source after conversion and verifies the numerator remains independent.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected narrowing to int64 in 2 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `e176d0536f386411147efd1b6bbac68807553dd020995f0f4164b0e60634454e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `b22103cc61de89d8da514af3fd1c3ae301ee06b8a644b24ac235d29a43dde911`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `794bda5a1a37176873bb3cf0fe3e6a85be55732efe79d8676153d69f5a1260c2`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `82fd8a8457b3ed0668ba1c88c71b8bbf7b5cb165de012d126ee418f11a55b54d`.

Go copies the initialized big integer into a new rational using SetInt. The model stores the original integer value over one; the overlay mutates the source and checks the rational is independent.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Narrowing a wide integer to signed 64 bits failed two controls.

Previous fingerprint `0d62da619284ff1386e01e302e899c5f5a5e305fb01763fc3f50ca15359c0b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e81402ed43bba1bea30a37090fbccc2b73c6b371f31c1548d07501290e07b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c88f7bb8ea28c124f47cf40c694e19f0a31c1972b5cb10a4467eeb3270e99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7d08143e515550d2c8a945cf043ac761ea7bd8e3eec19f023a884abf37ec48e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2e7566432ee697c5a35ca5b8cfaf960df923ca76a5c38d7bb652a09478d73dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618db0a260ef838058da98dcb1ba66f9c4eceb7e0d55764b2baad8c3e4c70957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b2f9b6f65fcf75aae1bcd406e594864074ee8dfc8e4b38c58d39fcd192f9c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e7089b80605e38421b12b9d8fc7538e9de8c876651bae6d376017da476cd44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0988682e746a1fcee682f81eaabdeaecd6d19a7670d4396ca8b47419990fe9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1421a48f6c6709fe28371eabea5f777ad7245087a0ee15cf98619e5e81f10e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe70fa6414862fd02a6df36d821e8c6449f08ad3c713b17d61b0bc74c189e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe44bd362e9e1cb48c2e03bdb5f8c9877e3b0eaae1063014210724e8139b43d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9cae30abd9b9a4644b15fe2c8ed8e14a582783cd487b1f491d3c6812eb51c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf36e6a213e78d8bf04959bfe9baa14b05cc4f08d0ccec6193084513b7aa3286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b755ea2f00b836c5f3d50dfe86f59c3bd00f37c5e4912ee6e098d27c1dceb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b49b4aec41c14872808daaec113d8db7c98d4484e1b9ef2ca57f34fbbe4d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa3597e69bb38fc4eea6151cad7b827eb15d1d77e56e0efadb3c682ec8d17ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb1b3d5fed4c42604e85590b77c4f9e26ca321e424b7cd42c28c7205434b6ddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cfa14edf9633d7377f28420353e3aa820810299c181f68b1fd2c48a7a7e0c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee3addf8b97c4fbc9034149beffd4d10ce1b0808ee8d8d43a05a16735643a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9775df83d41aa1c91a5af24521e654f5c95dc146fe318bd1d92d5be8019376c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebcb7796e9b4cb36a268d7a52d35ca06e85484202f53b48d956ba321d7712b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5b1b717d8934bbd35f3e7f4966bf5d45228bfd2a54e5f8a06b80f82b8a866b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc49e04209178b5c6982fa27ee222baab546a6a8606edf0ffaafc947732e6a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b70397e165086b0a3d35cbda3918fd3390cc2fb9ca9d453907a8ab9b3a8046a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c04f60276abc12ddb459e11836dab05228577152863e95a9b4a1e62c85f4904`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
