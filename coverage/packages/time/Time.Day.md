# Independent review of `time.Time.Day`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `439dec5cce05e6915dcd82957b9382a8ec096d2951f141e67d21ac7137f37aca`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c7e420abfa0fabc0a95bfdf87e248cd5395eed5f11780445db64c3dfa026be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e493e100154585b6f31e134da800dcc562ecb8b56e45ffdfc39959ddf29a959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2baa5c41c800f06a88653c4f520936897664f860f68b2fa506dad651f143d30c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a71cf97f6be4da1edd0015b5c83094e61fc96835f3bd330055f75bdb6732e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae14fb7ffa16a5c57e6e2fb98982bf51d67eba128f2e966374021a77833b4fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828057b6f79697a581d120e475e2cb708a3d0c3c92637f13d01b3b781a016781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b427340a2f6c68053d7987607050bffc7500d9153460c8105c95818176719696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01532720e2fdb41a54b2b72f33699e437ec6409a2a1be01a16dee70514592833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b246e235d11c4e7862e4c6f5742bb3ba0e5f67eb215641abedfea2ceb688dd7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d611c8ae6c60fe17815f2e67baef2648ee8313395b337ea3c60e0aeff905829f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ddc075783a7fa1ef1382a26b7d044de93b7fdaffda3b0a86491f73fea039b31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75a6fe3af992213d61f82080c372f5d663f3037364b39ceef51bce1396a69c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c5d3fa224731babd48e13d0a982bbfe0dabaef6a90d6268bef5194e4f73846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce1bde0d928c46c1915ab2de42354bad584031e6a201497adbe6a4fbad2ff69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7553d1b4368229624fda1d9d13e9b1ad8cb797840057b3f8f3f7fe80640ffb11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4204b15d2f0ceed9f054420a752ff8da21ae04599107290a894d7045ca78100d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b767ce3c2a08edc51e9534e60785e1aaaca0a6e0a9ad8af3f8714768ed3c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b05e8b14c0386ec3b7abdedaaec20294d4f666a363263bfde0270e6ff327c41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97d14871ea0bf6ce05edf2f7edfba5ec29ea8c65f080b4cb3277fe7e76fd01f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c03a488afdedf4987a3915225e87542991e2d3771b24acef26f07998521cb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71720badb48bbfcfbda858188ccdf3cb4dc9396e24b4609e0d5040a9c9aa81ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4664cefb02413a5ebda762f8e66647e5f780e7b574be5979af5439f98ad877`.

Returns the local day of the month. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `d92e1c87faa05a64211b3bf159031384c89d981f52021c0c6eb2e05e81c240d8`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method extracts the one-based local month day from the same absolute day split. The independent cases cover rollover from a preceding day and the UTC epoch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8b94e69cd85f6260b559c51b500c06f380c1b58fb59ac4a1ef4cdfbf435c22b6`.
