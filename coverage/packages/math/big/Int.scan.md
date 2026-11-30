# Independent review of `math/big.Int.scan`

**Verdict: FAITHFUL**

The scanner preserves the original suffix and returns the signed magnitude with the actual base. Dropping the negative sign changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the comparison oracle on 2,480 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all five registered theorem pairs. Eight independently derived literal fixtures passed against the pinned package and Lean. A temporary fault build failed as described above, and the restored driver passed again.

The recorded domain is ordinary integral grammar with valid bases 0 or 2 through 62, raw byte strings of at most 81 bytes and strings.Reader behavior. The native comparison checks result values and the indicated stream suffix, plus receiver identity on successful methods. Fractional scanning, custom reader failures, invalid bases and post-error receiver state are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-parse/review
```
Evidence SHA-256: `81dcb40fe1fc3f298a21dd2c20762b41b5c4febe55186f35f9a1d4b5a69a4936`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ca5316f0521060b356734fe83c3bb9acbd78c473151023e54391dbe758d3799`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8f74b2335b298ba18a18100f21f4e8e7e0e98c2e29ba00683e2c12b4d894b14d`.

I independently replayed 2,480 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `761783184c9cf486e0d389e153c4edd5144506da0c2cce9750dbbf500d47ef77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a8680a3030f369b25fff234c6d768882f51a5b1fa6ae9f620c678506a036db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad58e757d8c62a752839a5ef34e9c14bb366e1afe5fa1fc51ac903bcb5eaf061`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dbac4bed55cab0e3cc6f95dc6b268be758f88c12a0deeceb36a9b23eefed163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3373834a06e4733b3cd935a7c892100a2e0926fe8125ec1f34e0ef29ca1c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `472e772bb9f525e48fd415f203b8f6638263add4c808ce1749330400ba941227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed42e890f976ae5c571736a6ebba98a83e1f89a24376f14e0127a16ff09116f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443420534f23e0270ecc2602043294221659446d7073af37d58a93d0aef6ed98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696c8b42693856085e5a94db5b6a5006ba117562f590020f6c44aeacd6440a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b715abe2ecfb5438e9e282c7017724631a8c1e0d1578ea8f2f87dda7c110dc29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b936b3fdd350d139ea0ada8f1b83e5e7bfccc231861c8b2b3c7b0511826ebde`.
