# Independent review of `archive/zip.headerFileInfo.Size`

**Verdict: FAITHFUL**

Evidence SHA-256: `cfd39d91957504c7a696c8c6de5f173384d14d28455fca0348367ba8389e07a8`

Nonzero UncompressedSize64 has priority and converts to signed int64. Zero falls back to UncompressedSize.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `3df91df225f7a4ad26b274a33fd8d32233d8ce8609ab44d6b570d979ec70aa27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff2ab8a3d934ac62fd0a7e9f23a72b9f59e08de8ab139cd0d6a343c7595580a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87d2bac1425ee237faabe552a86a19497a4b505931f6ab6ec984aaa2fa75589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de6dcc0ffe76b56296a24f447107c575443594c8c8bc277b089ec74affa2c142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a3f21d044a0ddfb460159fe48ab2c55c34a404733fcb5db8046d5b5b5790f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eeee81951199d2f743b331a97d34213ff17152b3496f3f12fbfcae73c332b28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2aebed2146a3a75c70dc5dec042529c7ca81527c6047297de737a355b1f27a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dee7188af6a36eb61ad0fa86c337163228cc963750f6a34b7248ca11d8479d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efae5c22f781580179c98c50f24e3c888eed60a43a384a9386c1ebdaf40170f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26874ad11fafe1d9927a3efd8f97ffe70b6843f984af0145b3f4e6b672647f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd2ee2b8127d783ebe3bb5568a73c26937f225f90b28e2858185494dce4436f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `108cb34c4a5df18b3620a3209380ce6b9cc78ebedfff13c7b7c50e04f2f42a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6e0b42e09cdb2fa7db33088ff7d1bdf7bd3b47bf33c26116fec7e48a67382e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c89c44a849c19b9b7b06b490827146f5ce3b89f55b193547cbe1bec12884e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae9f8926b0e626ec0fc9fafea127fad7983d2442eba6ba37c3ff6c23f1d1c76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b06cbe526c2b60e3e1f44a8e6347ea6b727377f05bfe1e4a82f7e143785140d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f77190d7c865eb997a76e92669fb3fc72ecdd1deb357829bd5c5e81a877be695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48bc12f0b088c0fe807a62a5bbd0e88c72d063f1beb16c683dc53f67c41c7866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4dcc87eafb0b12a390453feb5c610d4a1bd08968ab96fce5d7bba960fd17091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd9343cfa2558831dabd213c262f24e85f8c2fef6cf938e7d8a530f16487518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36053f2d546dfdb0edfd1166a926e3d2b31f22575e9e2db612fea90f5cc990b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca3514c895a9e8b1c38d0ec263ebbfdbed9ae7cbfbba1cae98975c45bb8f1e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d5426a75fa36f1c60ef7b813f19a0e5d1ca5cc4af42f51d7652fcdd03d42ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dfac455a6d205bb461614feceb68640f027fb95d14df9a666e1e3e97539639e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7206875d0c9aea9b4d06950d08bd48250eaf2696256bf3d8c8771f49160e8457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cca7c61bc2868ee72303a309b15a2514597269ba2a5aabaad53c38261a6f0167`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. Pinned Go uses any nonzero wide field and casts to signed int64, then falls back to the zero-extended legacy field only when the wide field is zero. The fixtures cover both unsigned maxima and verify that changes after adapter creation are visible.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,520 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
