# Independent review of `archive/zip.dirReader.Read`

**Verdict: FAITHFUL**

Evidence SHA-256: `05b49fbe6913a0a18ec0dce43989f4c5176605edec8117ea00e532a500318a9f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4bb86c6f99a075a9027aa077620e05bf9f206b12407151c97d9036382a5e0c20`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a389e066f8568cd8c89499f432bf7f4983c9b951fdba67ee0f0f0bca3ec09937`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a4fe3f738abbdc7ba2c4ff1cde6be14aeb035878ad5c53257fc150bdf7cb1096`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5fb33a123974edf12d68fea417e631eebf3243d15cb531e52b9cf3dc5126dfd3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a658499b154b25f9938521d2983c24dcdba51296553160f3d4be37037952076`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `026ebf48db8498a7cd5fb4fb8b3a0e088482b5f191091a093b0ddead492e9fe2`.

The pinned method reports zero bytes without changing the destination and returns the stored error unchanged. The independent fixtures distinguish a stored error from EOF and include a nil receiver.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
