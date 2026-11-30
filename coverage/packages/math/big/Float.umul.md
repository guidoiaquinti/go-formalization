# Independent review of `math/big.Float.umul`

**Verdict: FAITHFUL**

Negative overflow yields negative infinity with Below accuracy, while positive underflow yields positive zero with Below accuracy. Suppressing saturation changes both fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,150 rows per operation using seeds 17, 2718 and 65537. An independent exact-rational quantization oracle also checked 61,890 moderate-exponent rows. All four registered theorem pairs passed the scoped kernel audit. The reviewer control checked ten independently derived literal cases against pinned Go and Lean using the native 64-bit word profile. The restored executable passed after the injected faults.

Scope is ordered, normalized nonzero finite operands, ordinary receiver alias profiles, positive precision and the six supported rounding modes. The native comparison observes exact receiver state, including exponent saturation, normalized mantissa and rounding accuracy. Alignment gaps are bounded. Shared raw storage across distinct objects and allocation are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-unsigned/review
```
Evidence SHA-256: `3d613483af9855b499a68022bc6517f1a01c2b3abba111bbdc7dec30f5ac28de`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `56f66f8523a53730cbedac47a8c3ae577fadcb0e17369c478e88af2c5964d14e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1a111e02ae81548ae57c69cdcb980957d701703a77d413b408e92fbca714145`.

I independently replayed 3,150 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `35091bcf9e2178844e6866806dc682d748e4ca8984835800364abcd6bd654a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5687d3a26bb242b6d763d0379a545dfbced19ab1aea84a62717c1efdf883372f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48406da60d480ba58b851135baaa6ac2d00cf928dc87b7f8d35ca7b527a9715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b85cf08542dd2295281444543a2ee096f4c5a18aafffb083e1ec97f6335a129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea44e226902417e43aca6e8097b4f0a46ce0b3ec20da1b9f75d11c5f293811fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab02dd530caf2e1ebbaf5fadf99d4e009b2d807624a9ed2a2add5ba97febc65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e1f8fc7ba0064c1b63ebe3fc5fac7138a95a6f0ad72b01ab57269c5c0561be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a218ad68eb02cf17150f49fdf53780d9d638d745e7260180ffd3cef5abe5565`.
