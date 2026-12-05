# Independent review of `go/constant.Int64Val`

**Verdict: FAITHFUL**

Reviewed author commit `56599df` against Go 1.27.0 `src/go/constant/value.go:505–515`. Returns the exact compact value with true, observes the pinned signed low word with false for large values, and yields zero and false for Unknown. The fixture also checks a Boolean panic.

Nine independent literal fixtures passed against the pinned native declarations and compiled Lean. Returning zero for inexact integer results changed three fixtures. The control runs all eight altered rules and checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer/review` from the repository root.

Author evidence passed 3,024 boundaries and 60,000 sampled rows at seeds 17, 2718, and 65537. Scope covers canonical integers, Unknown, and concrete Boolean wrong-kind checks. Inexact low-word results record the pinned implementation. Incidental allocation capacity and allocation failure remain outside scope.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Integer.lean) · [Comparison](../../../../difftest/go/constant/integer/check.go)

Evidence SHA-256: `63d464c6facea80b9b184200b834a5d7fa452b6817af4422b6f401f176cd07f0`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `b441f15ce01f677914e685cc0b8d96d9be99e12d9221f906ee7bc404febd4d45`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `6d09d487354666b2bd4248888eb5e35ac0f3df704c7d76b3baa24749495e95e1`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `cfba6f7b04903915b8a5648b3cb461f7c73a7143395b7ff8cf386abf7e3d620a`.

For a canonical large integer the pinned helper returns its signed low word with exactness false. The model preserves that value, even though callers may rely only on the flag. Lean and Go also agree on the Unknown branch.

The current replay passed 3,024 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Zeroing the value on overflow changed three controls.

Previous fingerprint `2bd4ed20470db75f7a1835726e65ce638b4f7968349b6281ff3c4629bebfc815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0874d35cf0bbc2cd2bc63de21756d5e388ef2e2c3968e4ef17094e3926702d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33afd03730b12c059befa455f98ed26f58ce49b747e2698952c8147a0c1c5090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6924bd4676cd1e9bdd34de70e7c6975da8f58b27129fb4bb96b7db5263fdd0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d2a28d22e42561afbaee47bf5de9eb6617322b77221d29889ae9fb686e4d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31f427d452b1dd9c6ec1cecd7604cc267cbe7796f86d5d5083a7e621af42c7ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `829210a760386ce48a7e4e699b5b1b99ac25288687a8e36ccf898a87f683b667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc5dd49f226539acde698a6fa51545fe74034005718d0b4cac4c491b37d27a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4156d61f991e6063af710d79c9bb3a88484320a2167e8488daa958299412b72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc54fcab9ea774072e7a1940372a1e2ac6b64829ab11f08648c3b55a1d51bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd0efb97318299d0f189c53f0876142cebfbc794a57af97d5c2062aee3e4a8f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e685a49f80559dca6b688367161e91a108bfee8a5b860c375563a6e9b2e19aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc668fbe17e07d871b22ee6c6fb780cf910bf311d154dec26c9ca680bb2390dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661d76b9b157d0dd2d0687afc2e9dccf3fe96f6ff5c43f2dd204a78f7fb0cacf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c7d23ecfa956f175f90f33f656ce51ddfc7cee5d1832b0f70eaf5974f6213d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feefc4ba8fe2ee4e0c03675c4327f9bc1849243afe238576ee7467b5630be7b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98b0394356c4a3e661f04f1e8bb0efe00918aa8669d4535ff00e2527568fd96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc35e9f0e2e15ebb9c40779ef4d2f48f25804a7197edbb5137f5d6daf1565b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c130242a9950efc288d9105becc178944e5fc5ec5b78a3b99157388c709eef1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac17477e8db0ffcf1a222d82d07392b80d86bcd1aae491338ff114f3f9e71ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25fe0c7f90795fbe519ccb246cd983664a3b83e3a843473891df676a2de14431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0ee4483df99c5e2bc93c3ff7d3b0204b7fcf77c22b5c40998d6d31cd0b3b52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b44f59f5441f1b50d8d1e9f3837caa42aec6dae3257a18c80199aa638ac3646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21d14ce555b10e336b611501bc34991a9ca51b3d1f1bbda75e660a65ca89ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f7eacf65c2bf4bf66fc2e0e7ebe250f3f749740b0fa5f61d2695325779af13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea91fa38d75d5af1a252e5f8346efd98f7417cb9508a3df423808f503ddb6d44`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
