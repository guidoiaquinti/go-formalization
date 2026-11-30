# Independent review of `math/big.Float.usub`

**Verdict: FAITHFUL**

Exact cancellation produces positive zero. Underflow of a nonzero difference keeps the receiver sign and reports signed accuracy. Keeping the receiver sign after exact cancellation changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,150 rows per operation using seeds 17, 2718 and 65537. An independent exact-rational quantization oracle also checked 61,890 moderate-exponent rows. All four registered theorem pairs passed the scoped kernel audit. The reviewer control checked ten independently derived literal cases against pinned Go and Lean using the native 64-bit word profile. The restored executable passed after the injected faults.

Scope is ordered, normalized nonzero finite operands, ordinary receiver alias profiles, positive precision and the six supported rounding modes. The native comparison observes exact receiver state, including exponent saturation, normalized mantissa and rounding accuracy. Alignment gaps are bounded. Shared raw storage across distinct objects and allocation are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-unsigned/review
```
Evidence SHA-256: `854165cdc279ddecc6f5e9902b64948ef0e7fda96634e247a957688d8d7c8f71`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a44bb118ea2b7f104c55683ad10b6e0ba488b8734861dc275c9c8a0c18984d7c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `80efec719976a62a8359be71f1e977ad915412903cd6f43bfa186ff8814cc6a8`.

I independently replayed 3,150 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `3bd4fb2226ced86193fc86e4053120a2a84567990f12d097bc8f9125f7f2b59f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8342340635cddca99d8bee63ab5bb46674d9459b9750d1d85754da3712263f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5aad485ebd2a79c8a63de212719f0bca5b29262f5181ec0aebf207539200d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b3396f63af8af052c6f5b4f0f733463462d56b6a7c72832be9d14cea93eeb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `859ba311bf7a7cbd37220799e675af7eaaba0ca902858cab498967ed8781f0bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f9eebd9783b1770fa9f2a0a9a9074c087caf5b3a8a365cfa098e4a67897b0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf693a295d6cfbf13bde77f7d23476c8c7c39c9dcd0825083e2a8cbceab128f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `587b72822ae985090cb27b3f17ba376ae7a7b215cd760f3d0ed6f4cc5b4069cb`.
