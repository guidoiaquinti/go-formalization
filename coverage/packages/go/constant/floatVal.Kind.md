# Independent review of `go/constant.floatVal.Kind`

**Verdict: FAITHFUL**

The method returns Float for initialized big.Float values. Native review also constructs a signed negative zero, which retains Float kind and has sign zero.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `871f4dc1c628cad042375368cb88b4d4be99bd30212edc6205443d31c95def64`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `3b3bc4f620835830832d96f775ece6760afa135b5b8e0c77016f098179b11dd2`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d512d667ca34df73ddda4f3addc9501392c070460d2b58222e6bc34607763315`.

The float carrier returns the Float kind. The overlay also observes the same kind for a negative signed zero, whose numerical sign is zero.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Reporting Int failed the zero fixture.

Previous fingerprint `48b8d7610fce9fc12e57e11d914176f26cf1a7a71ef56bba10581b21601003f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff69acf284cdcd447bad61b2bddf6f1acfb450e19985dd0b643b17fe9ffbc735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c6ca58102b6f6d6e631cc6e60e25b5e98ca474dc4de9507d370b88d993845fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4bc1fbb804ec1ecca537f21a6afba0c89ac5df5c3cdf4921c1fd90fbf01857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `925f19a1269707629b4a64c5df42d7855c1e68df0c6dca6f62b6ec8933962b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de99d5f17aa1b6ec852498bceb7dde2e320050ebeaeb895695730205bb35438b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86360000b4e55572caafc0aed8297795b991df7b23ba82c103ddd8ba8140a320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d6db836d9028a601edfb8a6ff583f93f643bdbe757c46b5e553dc6f01eca0b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c18a924996445ab73c9b76cfa1bc59139bb35114b84b06acd7ddea7324b18487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223264432182e0bda194452404d2a624379ed90301503fa08e44875327675ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48cd2314e35584f884d9e29d42ef536fd11688fdf72a7039acaa110c969ec29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08a298f3606ec97f764638b0cf9547c18f8dc80d6ef3cc2c0a4f5d4ab82c1c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a220ed933f62815e0288274eec34b9199318189d9cdedfcdac91f95d62d8104a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f88ce44d197d9e4e64d3a21a067b6e28a52cb0697b69ea14b8225e0db890fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f78acb9c88833ff86791740569ceb7abf70734ec77f30a3e23a62c90ad7436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e10ed3ac89401a641592ff95b11a273bd1ffd826155382b263bf746d8dccba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d89a63095353be0f58c91823a4c4077bce7f43990b30db575c66e4da3aca2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9d07cadee857867d2254b4745689cbe4a234817eb1bbd2e3ba30bdc7894c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cddef0cdf65e7bd3fdd8d663104ccda0e01a388e0a3458a7a5b9a0475cebe6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb9dd0f73b4ca2a4a520a31b71758a8b4d2cd0f1a48871f1b9a15ddc7a5389cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f99421608769bb652c583c772a01deefc8affffcd9e9a0275e387d3e574c3302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e9e56759df552b957174ede8b6c6b27b28e17c68c0202820296c39252b6d44e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9345b2f4bb9a9bb03cc7010bdfc584424028cd80db316a7ddf81d78378a1704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7519cc2bc4c2ce9911368186e1a2b8c5e08f8a3f0ce525a5a782010f435cf88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8a82e4b842c8d3ebcc327671cfe49afd41ca6bdf6d7dd483e085b55ec413a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44a1835b86cf3b53bea0b9a23d637208dd0dfe04d7b4dfa38ab39c95e564bba`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
