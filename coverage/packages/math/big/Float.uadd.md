# Independent review of `math/big.Float.uadd`

**Verdict: FAITHFUL**

Exact aligned magnitudes 1 and 0.5 produce magnitude 1.5 with the receiver sign despite opposite input signs. Forcing a positive sign changes one fixture. Positive overflow retains the old exponent and reports Above.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,150 rows per operation using seeds 17, 2718 and 65537. An independent exact-rational quantization oracle also checked 61,890 moderate-exponent rows. All four registered theorem pairs passed the scoped kernel audit. The reviewer control checked ten independently derived literal cases against pinned Go and Lean using the native 64-bit word profile. The restored executable passed after the injected faults.

Scope is ordered, normalized nonzero finite operands, ordinary receiver alias profiles, positive precision and the six supported rounding modes. The native comparison observes exact receiver state, including exponent saturation, normalized mantissa and rounding accuracy. Alignment gaps are bounded. Shared raw storage across distinct objects and allocation are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-unsigned/review
```
Evidence SHA-256: `69e95ed698362d81e2d7c267b50aae593d0b49dc30e32fab21cb286df38513bd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `65102cd94f33dc4b9812e650ffb8ccf46493477d9edc93ab705cb88db8bd2070`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1c65fd9dc4f8c6fb641562d520faee98e4f8c8710e4ae44b3e61f7e8d0975a17`.

I independently replayed 3,150 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `de67f1b436431defcf058339d0e84bd8066e8bd125bf89fc66428ef66a1c2363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df875b6091208e168b0fa605bb7e4aec1e202adfce9c904fce003065f92b5761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9f59f7e7d2392af288ecf950bedb6882526b6c22b5e13b7398341d1a655e88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd00787263e9e28cb65d11e08005f206d0a908abb28a4fd4d9272c2db76e16a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104053c9040667c67c820d4fafce3bde3b710d13ea95aa39cc33e91521b6c78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec230e75698bfa4e95225460a9852cf465a9fbf6d20ec5837957a2e6ee2c56d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f63cd384e5321ba2c00e55844b37ea8e3bfbe7bd1d54a2e19db8f0b4a6cdb255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a0bfd7e8bc7604d9a9e10ffc1befe344aa5d03fae508f2afe3a32f06c9b6b7`.
