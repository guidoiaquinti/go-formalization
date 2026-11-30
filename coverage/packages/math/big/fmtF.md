# Independent review of `math/big.fmtF`

**Verdict: FAITHFUL**

Fixed-point output keeps zero padding before and after available digits. An empty mantissa with stale positive exponent still prints the specified number of integer zeros. Clamping a negative exponent to zero changes the 0.0150 fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the decimal oracle on 4,860 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. Both registered theorem pairs passed the scoped Lean kernel audit. Six independent literal cases checked exact Go and Lean bytes, including raw prefixes, marker case, large exponents, stale empty metadata, and nonpositive fractional precision. The restored executable passed after the injected faults.

Scope is normalized decimal digit storage, the recorded exponent and precision ranges, and visible output bytes. Buffer identity and unbounded precision are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-fmt-decimal/review
```
Evidence SHA-256: `c8c35d8a488fd20da99c55a03c02083bc6135ff91edc529e9138b872823e3be8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2845504359224bf971451641326a87388f2f1307c02e5b44f1eba7bd96184023`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59ab5f055e18cae06e1ed99203859c59c6fd7f980311eebb2c7211d2c809b7d9`.

I independently replayed 4,860 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `cc1c9620cef19c2ab3a873c5c7a2bdb6d5ffef34aad5786f7b62c1fa33160d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd021f1a5cfc89a5a37a5061f97ee4d9af896a7748fccefdf4bd4dbe286719e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `213a421ef90bc1a7a27fdfd09d1ba0feb404ccdcc47dab393f042a76690d8213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d2ebadc519ff3c26636df1d7bfbab590effcabe08f5348e038b9e83cd4f9799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863a52449c6f56cce4fb86c1a099d00540643ebba4c87da482901cf7ae09abe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163063817b3c031f045f846c00a6baa93f2c547ff5c1ce1342fdb64fa77b2c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba044e3a2f046c90a8a1c2b62d482c41298c62554646370ccd505e964d25162b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acf5cb6dfc880255ff48623cb3791b88acdee5a972d2856ad88dafcd3656382`.
