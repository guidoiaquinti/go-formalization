# Independent review of `math/big.shouldRoundUp`

**Verdict: FAITHFUL**

The source rounds a final discarded 5 upward only with an odd retained digit. The normalized domain makes a 5 followed by more digits strictly above midpoint.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `cf2ceebd1fb35e942754175cb03f5bc0dcf13cdaa1c3c1f7f0d7d3cd48b3d2d3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9c60108467a9cc033dcd84a30ea0cfd5f831546968fca9dd8d9a149b6422c6a9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d467866291a3bff828b2521f422d060a343302f3a0c52fee3477c96c096dc05`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `8e228c013f4a788e12fb1660bf63d9886b86e313762fdd3a0ca96620cbd5424f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c60da83c24879460d2712843e2cb0ea8b04c05eeebc8ccd5cd192a69e81654d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2a01043741793b7f6af3af63bb1c75c6db4c2baebfe3214adfd5417ee11748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5054edbdb020955df0cd5a58fe9feb3913ca05efc601af6afc7b28c74d0b18b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b1ae5e4712c205a4d2495dab0c238ce2c4e3e9cf273a534fe1f04d2363b276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bdec20c2d45814ac669a5355f3de90e72777859b6e61914c81f65cd792cae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c55e4244f0558cd0466a16469870a71bf44a16936fa140d55a3f07f6a225538b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40aac61db419af6f11b5658107c9a3a7e2921de554833d43ece4d3713f45c775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b307a77071b6865a6b1bddde003c4b8b0672eb06970de366fa0906a0c0d44e`.
