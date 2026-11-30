# Independent review of `math/big.Float.fmtX`

**Verdict: FAITHFUL**

Reviewed author commit `55ff1e5` against Go 1.27.0. The formatter retains the required fractional digits, handles halfway rounding with sign-dependent modes, carries into the exponent, and pads the exponent to two digits. The ten independent literal fixtures exercise normalized fractions, shortest and fixed hexadecimal width, halfway rounding in four modes, exponent carry, signed zero, signed infinity, and prefix bytes 0xff, NUL and a vertical bar. They reject thirteen incorrect output observations. The corresponding kernel theorem passed the scoped audit.

The full author replay passed 5,400 fixed and 60,000 generated cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewed finite inputs are exact dyadics with up to 64 significand bits and 96 bits of stored precision. Native wide significant inputs, exponent extremes, other native platforms and allocation behavior remain open. The public record covers only b, p and x.

Run the [reviewer control](../../../../difftest/math/big/float-binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-binary-format/review`.
Evidence SHA-256: `3dfe1228f0d015d583d18e9f00ec5e636759f6944114b6599fe1b6b38056247b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `965314dc1328058f5fbc94d5fe7872902d7dcdaf7ab403e45c430d8280d60ae9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0b74358877e9f7f0262caf22cfd33ec94a6b92e177c07a9181d47466351bbab`.

I independently replayed 5,400 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `056b41c9d4237958dceac1430fbc32dc0310cf2567f16ab0bba1c7834dd69787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b6c52fd1975a554d5e18590e32bf146f35a69af1d08aea98416a9bee1657dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d04e79643a870854453689225473c8ae943aaa46cb6fcf095b92032ddae02d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c145d037e83924a5d99fc859f0c6132e0220917f79e2200fc2d2790de760b79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77fc48f79a6d2f8638c7be63873a4aa79261eec2c7e6b09ab994f2ccd4a56f3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f2be4945cba517317476c6b0382275cff5c3b8eb4fa05c11f47cf186630aaca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b19b5b81525a4b1f10175db9205a1c980b7b154d624cd7621c53707a74dd9a65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730ead093f68e24b96cab80f1aca85fd5c37c4afe90132119d787da6bf3a36a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ccbe48262cca1e79bcea6332826d3a640e2fb8884a1fd2c8c7d26795952a70d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eafca3d50ea1bb5c21c30e79a0dc7d57da2d5648909d0ce9998332b34ff4366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220b7c6e00a655bf7a5ff44cc1714362c36b57607096369ec8b91a1cb937a257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7d66a2432651747d407160b376799c537316b46e13bf2ef5369c95275e93730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a5a7b2e5bc12625da498e9f6540b5c86cde28d7cefc16069b6d53b2388d057`.
