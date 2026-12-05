# Independent review of `time.Date`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateContract.lean) · [Comparison](../../../difftest/time/date-contract/check.go)

Evidence SHA-256: `e1672a34e4dc51f09f38f328a92eeef8bc59769b81a250ec974e06dada4718d5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9416b752564aa58e96a616c91c7fb8e53c93021e1f467b951fa5848276988edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5891eb7c7b78628dcacd1e3ef65ab55d0b8b4fad0202d1588dac46782cfda78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4132183f72a82b5f129fdcdd29ea566f8687b61dea32a2deff879ce4d67d0683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a59c34632541bf7bd5aba84587ab0126098c6c3d61ec27dcf2a65f673bac20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e03db6bb3daea90fc0cd3e9041d840a414bcb9a0c92107c1daa41278369bcae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333b760bd3daac79e8556ead80ae68d233f1b9a761b1aa78907d1a4fc1539567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d24d5470589f7d3a9cde0919f2a430633ae0c6fe574d3184b6f642b0bd37608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c281d7ef3b55e5c00d73ca1052c599e7a5ddd8469b15978ebe09a7f623ecb0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c843e7f8ee7915cb69503857649cf56e138cea0970b146a8a54b0827e3a677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752f05fa7167f5c7e948df8f6e8d5b25530cec00023d050efb46d24c0ac502f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01c0164d40bcca5f7296733b2c24dc63ba89d93776e09b77967ec2e352586e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9afef1ca9df8968dcbd7f196057ada3e7181d79f73d719ec7216998c62b02702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468ec7481fb9d4b7ec8f46e2eef2c5148eed937e63b995920ee5257251f46905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f18f5d902da9699d66f47eacd493c594c6eef406341a6942738930084961944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d23a14ccc0c8af444e952720a18efdd65665b9f6cc7d6764fcb7ccb5e69fe53a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3d1a7b7c98c8f10c435426e676ebbaccfca79a64537b37269965fb925723d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e3bfd236dc45e37b8265fbe8e978afc5f0f87d84bd46865990c60d03aa415e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3968b9aff6788f5b77d71b7798aac6ed8a5c446d80cd2299ebf1e6918f303421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a0c7a3c5ced5f5256e4bf7f43a8eb920cc66cc262b764ab124de264890d2e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480c9cf3c1782218f1a5bd04035a42a2e194fe2ad8ee7bc79b58cc9c19221c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c121b8480b075e4aa9e4969dd0c620e4301abf93a1b3ee223d41043f5f1d84`.

Normalizes civil calendar and clock fields, applies the selected zone offset with transition relookup, and returns raw time words or the nil-location panic. The pinned source normalizes native integer fields, converts to Unix time, and checks the first offset against its interval before choosing whether to look up again. AddDate advances local calendar fields through Date, preserving nanoseconds and rebuilding wall time. ISOWeek finds the Thursday in the local week and uses its year and ordinal day.

Pinned Go 1.27.0 and compiled Lean agree on 1,404 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise nil location, a one-nanosecond borrow into leap day, month overflow, offset retry, and the prior year’s ISO week. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/date-contract/review
```

Previous evidence digest: `76801a788fafcd74ec3f804a4248f85f5ec8b8fe334b3e15fa7e9db4d59d732a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model normalizes month and clock components at native width, then retries location lookup when subtracting the initial offset crosses its half-open interval. The control distinguishes the deterministic transition case and nil-location panic. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,404 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fee6567707e958b2e22de368ba1721ab9fd4b5ef7cd44c6247021d0bf7d3b273`.
