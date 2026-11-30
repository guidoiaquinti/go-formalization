# Independent review of `math/big.Float.uquo`

**Verdict: FAITHFUL**

At two-bit precision, a quotient infinitesimally above the 1.25 midpoint rounds to 1.5. Ignoring the nonzero division remainder rounds to 1 and changes one fixture. Exact quotients retain Exact accuracy.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,150 rows per operation using seeds 17, 2718 and 65537. An independent exact-rational quantization oracle also checked 61,890 moderate-exponent rows. All four registered theorem pairs passed the scoped kernel audit. The reviewer control checked ten independently derived literal cases against pinned Go and Lean using the native 64-bit word profile. The restored executable passed after the injected faults.

Scope is ordered, normalized nonzero finite operands, ordinary receiver alias profiles, positive precision and the six supported rounding modes. The native comparison observes exact receiver state, including exponent saturation, normalized mantissa and rounding accuracy. Alignment gaps are bounded. Shared raw storage across distinct objects and allocation are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-unsigned/review
```
Evidence SHA-256: `0dd5c3081d946eb2bb88890eed920e3bcd788d0eca73bc00fd2064970b9f0b30`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb240f5946c95994af6c7973e8d8626581a5e6306896fb97d5a6a1874460eb94`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e133201b5837ce303057e7eb117518086696d6241680122cd0a083e8aca47b6`.

I independently replayed 3,150 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `8c75ec3f9adf047fd9588b2fd07b0239e8ec76e63577b5d80260572a1965bc5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7786a99ba7c986386ff61cbfb57915943920985347a4dab5236034acc78c22ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0b55c40969bf9679e6d7b257d93d4a3b6b1ead2243c0cdc15d29a906050d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6c5838ab08be5a95135361e4bb60831c443da0207082de8c5a0eaf15b54686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c38bde7e7bdf7b9644e0d54fbb49ab3d2ce0d20ce74fa7c7c3464a0be1bd2829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda62506069d2593dc5b2c94ff6da733f7fba41f042d7ad5781df81738ed8373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f5074dcaa115a104ac9610253a99d350bf64309d0b5175b5f2b75a428d3d515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b63f4f195299cf5ad5a2ec642b88fb85da93cf2bdef144a69986dbe17426470a`.
