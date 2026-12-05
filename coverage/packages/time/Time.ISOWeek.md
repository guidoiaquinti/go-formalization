# Independent review of `time.Time.ISOWeek`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateContract.lean) · [Comparison](../../../difftest/time/date-contract/check.go)

Evidence SHA-256: `0832983cc1d70650973088e227335deef6776c917410f2502efd6ba173286370`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9f1da96ee69404f1b0b2cdbf58cb23ae803eef4e83696380a813d83fc6061c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6cd7e795fed37235a277dbcabdcf5e95ca3e94a7ac44b4e505fbb23bbc74d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d23ee4b36f401abe458c605eaa8fd7a04351c3cc4de8541b192c764e7f5dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff1bb7b84426b6801927087fa6fb57f74e177d749224f9eb841cb590f40dfbbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8667399ca0cf0dda181f24660a6477be456274bef1206e0a03f9277f6704cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3a776a9ce0e73513d01d4f6a3864b1874c5a3fbb92f89d6aa565fcca6a508b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e3962e026bda7d06c39163a8742ac8d09eea9a0c83133468ab51b6f993eb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7ed08b6dd16c065fcbfdd5607181b83670b75999f16e35b262c2760e604b90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792c636ae3c0df8fcefdc9ab887e64ba5122ba6dbc9a0a442c8ef7ca080d7090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3330fd9f7291ca3cdef37cad55bc24df2d13ab5bad99d68576010938c1f94b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d74cc69824ed0a58435a67a15f1724cbd0ab3a4a88ab906ecff6236e770d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f69ae7aa1b5b2a8b3b633d7a18bfb00a7b64a48d174cbc52690d6f843738ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79014d57c77fd8735172f0093ccb9c8728b627dd9f8e5fd5dae2e7faf678f308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6f6af79146932d61ca640edde9a841afc1a554523601328a4e06186c81f5ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dc22d3addefbf22efdb4a6f0adfe9afcc9c2bc36b1f916c4c6486da527f735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75139d37b744d66e0b2a6e0401f8d1555b66982979cbd72dd9939f1d44b06c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf612c074ba3fd64c84dffe370c26892eb01d1e3410ebb55fa27bfa8feedbeda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e592f012088cbec512209424079dc76288a7a9cd1ab9f44c51f551b015548d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c595cc8527b82a1c7821d78253723309fbcdb67ccd5b8e5e5b15a62c207ecf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4df3902b8f8c87c799826a2ccd0298d062472ce4585a4b76fec165b10199c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b95750cc11b701d3bda24dd2db22bfa95dad15dc0d0472a08a8a3f10ce121e4a`.

Returns the year and week containing the local day's ISO Thursday. The pinned source normalizes native integer fields, converts to Unix time, and checks the first offset against its interval before choosing whether to look up again. AddDate advances local calendar fields through Date, preserving nanoseconds and rebuilding wall time. ISOWeek finds the Thursday in the local week and uses its year and ordinal day.

Pinned Go 1.27.0 and compiled Lean agree on 1,404 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise nil location, a one-nanosecond borrow into leap day, month overflow, offset retry, and the prior year’s ISO week. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/date-contract/review
```

Previous evidence digest: `b6ccd41b5106a05d2048fba45efe5023e668675dd271fcc20f1ef862526db0c1`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method advances or retreats to the local ISO Thursday and computes week from the one-based ordinal. The independent control observes a year boundary rather than using the civil year directly. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,404 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `76a8cd13456c5e3ac1c6617a4161618098819b5034ee8c71890f9083abb4fb15`.
