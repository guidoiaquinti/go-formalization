# Independent review of `go/constant.newFloat`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Allocates positive zero at 512 bits with default round-to-nearest-even and exact accuracy. Native checks the sign, mode and precision.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected substituting binary64 precision in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `32fde99d1c511f1abf65062b81302eca6a6332a0ebf94afbc478b76f23fdeeba`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0453ce43b8bdacd6c6b3a49e0925b4211eb0f0554e5bc772099731b566a2ae24`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `dae5d226be473f612e1fb40542411951a5a4b57c6576e7498dceedd69576bac9`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `617cd48c013a0f40485ba090196095f32c1359e03930346302250c2ddfd02ed6`.

Go applies SetPrec immediately to a fresh big.Float. The model captures positive zero and precision 512, while Go also checks nearest-even mode and distinct allocations.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Using a default precision of 53 failed all four controls.

Previous fingerprint `f7b842491fba10eefc598adfae3c105a6ca9b223e82277b012b5d68677170e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b12296c61fed5af7cac80412a728fe8226f317d3fcef53e7ee1b5089dc6a0c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5fbefee8584102dbb01d7fb96b62f12023307b79e8ed8bd0e7750c8d263f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487650484c38142f7ca6543810c0b97a0095dae657c7837f071e30b389222f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0aed951bca997edccaf7ae33972c1cdd981adca36be4a57058ab382d99c5f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89d60ef1dd8f848912df200fb8dc8f15508459c9a116b1d87a5a1bb7d2198d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb40811562bfd118326a6459277f5b3c1dbabe53a212a7ca03636512d1731b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f1c27fcc37acf9e498c42963288f65edacbce9c3bc8de6c83839acfc9a7dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `139baf0e5a8c374ae2e6d3306fc1482f53e728a2a503264b4ddc612f5fb32b1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7ebc64370344135a3c22b7493497e56ff0a5d09eadeab6ed4cdfc0b927bc25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2fc897dfc54ffc2de8636497f651115a34213f80be2baa81957a66b902df2f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c450b7327408a0d6d20f592e81ce34f02bba9d7d2f908cf51c730583f2e15b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `127dbc14b52cdd4c2f41df540dfacace4ee025458f257e45b86a938b19c687d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56d6e6a994d30615f9067752ae0cb9ae40c6ef315099e08432b9293e6d4a37b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53652013bba613ca1546e5931af3f350a2b43889da303b3890a0024a6bbe5bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf74fb55599222d7f91ca8cd5816207059f46af6a3ea39ce4583fed5dea86f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12829c0d84de219a4dc421b5998b51e8af860a3a1af4758841c5992589a4986f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5704c6f651115ab87987f9d2ea904aee811f1d45e90bebf9aa9f12936f5ecf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39c2e8f072396e5c23bc968e20b34a57e35420d30dd90358173efec06775878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd01c28990cd28a6da01600f1e038de6aad950f74aabfcd6d51b444131557ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a034a5d0462a5d8b2a2883c3aec4a9c3483f152cfa0dfbd7e54e1998ea67a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474cdf0a51e11866eb40a4794b3b60bdc5781c5fa1a9dc802c99cf8ac04d57c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65056a92a316d8b95562195e839cb920722e96941d2fb3d864c865576443f770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fbf31a98bd35348192f2d01b2a350279a47fb1579bf76e3cc7bf42761b64047`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8468ac4e24f7562144c64ec9db157f850458f32d4f1bb5b47a129ea39cf7bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24936db9d9842eb6fc6c54b29cf2134e35bad9ef31a8aee3afbcb2a8b28387ba`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
