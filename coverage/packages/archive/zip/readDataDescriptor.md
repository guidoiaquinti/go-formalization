# Independent review of `archive/zip.readDataDescriptor`

**Verdict: FAITHFUL**

Evidence SHA-256: `8d1dfd9cd84df845c24f6211ee3c324edf91517baa46ef10243bd39fcfab5d7e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a40264bbe5f7c482f0f6e04950d8bb5325fdb88699e665e0b8a5637af07c3ca`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c5352d65d6f6ec98f0b497bd4839d07a4c19018e15caaf64bc5d34351e494f8`.

The source looks for an optional signature, then validates CRC after completing the remaining read. The fixed controls verify consumed byte counts, exact terminal errors in both read stages, signature detection, and that surplus bytes remain unread.

I independently replayed 2,956 fixed and 60,000 sampled rows across the descriptor read and write suites on Go 1.27.0 darwin/arm64 with Lean 4.35.0, using seeds 17, 2718 and 65537. Nine fixed Go and Lean fixtures distinguished ten altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/data-descriptor/review/main.go`.
