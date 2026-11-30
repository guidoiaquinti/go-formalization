# Independent review of `math/big.Int.UnmarshalJSON`

**Verdict: FAITHFUL**

The pinned method recognizes exact literal null and leaves the receiver unchanged. The other direct calls delegate to the text method. The literal control distinguishes the null success from the text failure, checking both receiver and error message.

Pinned Go 1.27.0 and compiled Lean agreed on 61,050 rows, with 1,050 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control checks five literal rows and rejects five wrong expectations across the three methods. The scoped kernel audit passed the registered theorems. Scope is bounded ASCII input, an initial signed int64 and a nonnil receiver. The differential compares the error message and decimal receiver value. [Independent control](../../../../difftest/math/big/int-read/review/main.go)

Run the control with `go run ./difftest/math/big/int-read/review`.

Evidence SHA-256: `23ae6a2f3f37408b65117501790c81d66caaf0788ec15b2c5bacc37f8b08543c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `605b3518be3c94ff25fc7ec0be20d7421326e11db6f855d9b76b4bfc3b20d885`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7db808dd25f3c91a84843f3a46b2a53345f268dbfbbcb9f3dcdcb954629564f0`.

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `3fcdf0bdd83cc283d9c13cf66c940003e3613ae49316fb2c9f8dbd0dc9b61e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88634402dce336247bf78562c339f70c4545736dd54b4d3aba3ade7aff205eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5520f77dc85dd2c2c88cee3a38adb4b8d739dca05be7e3ae5d6409b73cdf46dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e511699485edfb9fa0b48226d4069b3023d4c20bf1def7699be86df294e196d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b4c7f3f0c0e859f5c9075dcf78c99e5735a2f9e4ebb9f386d0309bda60232fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7644d6512a354d0bbab1524db0c298d50a19bca07d71ffdcdce95bc06b5e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d076c76d30e3e566bb5955cfc8180dff64bc4badd6f5b6db973468fb49712be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b8b6e2d1afe4f7a62ea0a4efc1e482dbdd24058ab3f005560ce45ff0e15542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e28c7a6008dfab289b39e7a5c48a9eefe68eeeae765bdaece1a3ecec20213675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34c9d6cc8f1a02cf0e73b3f6c9902e1d35f43f50e4a232fb4db8b58022203570`.
