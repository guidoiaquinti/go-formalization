# Independent review of `cmd/compile/internal/logopt.byPos.Len`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. The control includes both empty and populated diagnostic lists. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `2c590e8a9a6556d12e321931ad7b3a197f07d56b5a4fce54fb46e4d324ac6994`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05b6576be5555eefe45b938e1b69e304f16f87645760bef1b28d9d7938d12199`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5a2469e77ed6d08018b35add7ab727141db3a9ada5128b1feaf6cdf49119d1ee`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `ee81a22fc43ce4ffe07ba57ebaa232a0ae3a98764ee769fbb19e11584f2fcd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `924f65233dc254979856faf5e290456927d4a9f65a2b654834cf3ac1ada0429c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a40c52a34b7177ed74bf9a029ed799d1428ad84b172a64b56ed275b98ac6c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130cb4c9fd1ecaff1277f2ba1c8c25c17f825f1e438055da6c35553aef4c33b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5ee4fa81607672759c7d2e0de46b258f6640a967456b201cc295ee216c4525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4463541d6e2f88eb155fbb5ad4bb3c93e5f118336f1daee38236aa8f024db6a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb914804ed42e715ff800cc7d2f71e0bd99f86d18e715622fd005efc94a75bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30bf2045bde9d17cd990d1db79a2a1837a88fa19b1742f91b46ecaa88dcb0b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e573d22292f82482db64bd732a4121d09b9fccea5870892dfb1a7d9d2a5ffd3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e5230fd97843654abf659c4a930012e2eff5af8e59af17b816a8cdb42a5fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191acfcade1d0d8df3764f676f540e14df5e9b9b6a1d5731e114c671c1e9e37f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca37f0a9b4b5fb702dca551f0f372a3858a1c654cf3491303c850f0ac85c5b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a7272f516168b7d3e89d8246875945ade38208bd998dc280e68109600b4cfb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4eb2cdbbc05875f41b32eb635559f9ef130e9160f8da17305e4f4326b99224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `385c74a111f83220adaf0e5f9e534de22718e737ca9ff5499ccb76eb41cae38e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cab149a7295b50b8d16bc46435f10c2c58b7cabd41ebe9d51d960c4be52c991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01cdcd92e53710ce90b1742425a67bbdb5b2b5864cfb3dd9ccfeb631b3dc2a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209d2cf2a6394f969a55a587baeab02c03337a5fcbfd9ec6a40c9111194ea6ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dfbaa0715b8410e0976b826c6dd264df61be5f10af28f1f55d9b4e0f7eb55a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ddae504c51edfb03dce45a271943219c772a4b1e3350a7a2e967f3cb184410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66318f2971998ea75c7952d5da033bdcc1467cfd23553b3305a19aa1517632f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9d00895fe5b220dbaa3f8d7cb7d6652b08afe5ff7d61167c1209015afcc81d3`.
