# Independent review of `archive/zip.openDir.ReadDir`

**Verdict: FAITHFUL**

Evidence SHA-256: `d732808c442b3f27f9314c16af95715042cd2555686f580c090105bdf5529af2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b3756b99cc454061ae5bf138ff9c2f79ea61e3140b238dd53d7baf208ae7014`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8303d99b66c6a382eb3c8db2d059a3624d0c0e7e9c92a9b44a1a34c90744d566`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0a4d35cae9e7f4422d1a4ece0cef535bded6c76c77e7bd9ea63fb3c2de72e1af`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd29a4d6f2e50fea93b0091a9cc275c0acb91ead2457babac98e782207f083c0`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `316c6287ae5581f506d380a488627308c05313ca0f339b15bc892f270d312c71`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `45b1fbed8613ce4cfd8146e9b646afcaef94c76a89c3a5887afb5042b96fe968`.

Positive counts cap the listing and return EOF on exhaustion. Nonpositive counts list all remaining entries and return nil on exhaustion. The control checks entry identity and cursor movement across two calls and rejects advancing the cursor when a later entry is invalid.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
