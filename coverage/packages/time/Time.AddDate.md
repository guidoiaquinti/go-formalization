# Independent review of `time.Time.AddDate`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateContract.lean) · [Comparison](../../../difftest/time/date-contract/check.go)

Evidence SHA-256: `d60d5dd2cf3b93919341cce82e12ab856ac133a103c07984ccce0eb054db93a9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31631e4c8589938c4a8b156e7693c08ea4fba42b5e0bd434ff85af3fb6e23cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e2118520e73b6660672b2cc3400e953ab0e24f9555734b9e69aa6dbcf376c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d25c10ff33303034d618649456573f8918712dd8213fc40e247a8c02756924e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76da2b0914e9cacd5ba32d7d66b2ab149f07f14581ec0edc36f06c0effe6578c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96752a232dcdb73eb79c9f96989a3ff112849b07ee60a9c0abbc226fcf73ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861023785b1b0dc5e8a4a64d37d10604088ca0ffa375adad5492da90ab099005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235f7e3526b77bc45e136ff35b27fdd0172468d8e01bd05051fd24cf26f2adee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02e5503ddce503874798a740732be8276aea2e3b3592444c2e2fd4f5f30914e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1546e832dd524fc322c519e59cbfeabf0309b2cfc8af9c426782841598cf71f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b8c5a6650479452f39d75b37a37f8f7c62a33ac80337372152c75b41833984a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a872aeb7cb9004c4c35e4e6dc7b527e9b82aa72228047dfec869ad8dec549d47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb73107812807bdfd80c885f08438582b7183c58109803847ffa4ede437257dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03e9f41607c78f29e5dbc40b882e7b3e330e78a06a1cba101a62e502edf3cb19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5136af49082beea0e3f08d3ce9bc791564a5004a2ef104885a72e4f8adad01c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb3d900bab3c048e6eaee0f866e2e7d46dea21d739b95ee13c2f1aabf5e4f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c442e49d410f95f7bc1388746a3e140b4f9451187049b66373d305061fb3b8c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83861a0734aad2c1a8fec6a2a7587aea12a1f88c530f60966936a8e145617424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7cae3e2de68482a2d1776803193e523a6b433ccf6acc060138e8ce97154a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `231dc1365fee409a460bc246dcabbc01e2f1ad72b2edec0535183609a9cc9d89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e6e3c4e7f4af4b303fb73f93e42099488b801f78fef0a6956332f318cc5ea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ff85c68db1b0ddce6fb43e46c1957ea5413915fc9300c0dc0477a93a722343`.

Adds civil year, month and day deltas while preserving the local clock and reconstructing a time in the same location. The pinned source normalizes native integer fields, converts to Unix time, and checks the first offset against its interval before choosing whether to look up again. AddDate advances local calendar fields through Date, preserving nanoseconds and rebuilding wall time. ISOWeek finds the Thursday in the local week and uses its year and ordinal day.

Pinned Go 1.27.0 and compiled Lean agree on 1,404 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise nil location, a one-nanosecond borrow into leap day, month overflow, offset retry, and the prior year’s ISO week. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/date-contract/review
```

Previous evidence digest: `b1e18aa55cca8293940cae6daa4827dad00d3eb01acd98ccd72a4c34468029e8`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model adds civil deltas and reconstructs with local clock, nanoseconds and original location. The control distinguishes leaving the input seconds unchanged and clearing its location. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,404 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `587f1be7599a21bbae8b6a603c8ec4d3d2e1c5d084514e3e486b8e0121c1dca6`.
