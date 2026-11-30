# Independent review of `math/big.decimal.init`

**Verdict: FAITHFUL**

Pinned Go clears both visible fields for zero, cancels binary trailing zeros before negative shifts, expands left shifts in binary, and applies remaining right shifts in native-word-sized decimal passes. The independent control checks zero with old storage, exact cancellation of part of a negative shift, normalization of an exact positive shift, and a shift of -61 across the native 60-bit pass boundary. Native checks preserve the input magnitude.

Pinned Go 1.27.0 and compiled Lean passed 65,544 rows on darwin/arm64, including 5,544 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed five literal rows and rejected eight altered field expectations. The scoped kernel audit passed all four registered properties. The claim concerns normalized visible digits and exponent within the registered magnitude and shift bounds. [Independent control](../../../../difftest/math/big/decimal-convert/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-convert/review`.

Evidence SHA-256: `c1705b11f1d164c3503ff9199ac2fe911c3e162ed9c9d25b78b42e915db54645`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f619f2b2e540cebfb188318467504c68b9108155fd6a2fe6e7c0d561fba4960`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be9cc7731aab43df21c3efd6cd311e191cd9dd755523f6c542a238ed371af924`.

I independently replayed 5,544 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `c1b50677cf7fa47876b1a996cb3041f5d01408a5248631541c24ec6ccd832e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f1e3affe4a28a6e40102161f4ec9d3127e17f9f595290053584f8214723d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d693c54f2a3fc68b8c50e23dc5dffedb2815452dc567c4f7b74fb53722b3d76d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aac4d3b64230a9d00aabee58f40487847ccd1669544656ff963ddf95bba803a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7bc7db689beb3dd8a34dfd1b88808a72b0c3344cb03ab6ae17059bf0a04f629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e0262dc105c7feaff5891b2a7e0e15105bbbad2d81bf31aa89a28eec44f143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78ce1f45a3aaae8fbd90c3c0f5fdeceecb90bd4e514315d0f0cff8a0a1f51b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c46d2f98e4fa3e338542681eabec8b46fb1483b2bfacbd1bd8710f7996d1f6`.
