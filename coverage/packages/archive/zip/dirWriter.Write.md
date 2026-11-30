# Independent review of `archive/zip.dirWriter.Write`

**Verdict: FAITHFUL**

Evidence SHA-256: `12c04e436ba04ec0ce6c069372546656d21fc32cbed952fb5648851ea1287086`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c18242a21c89da68abdfa4bd6e019a48e83184b7756ca368eb30f5fc98725d7b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5a9b82e31f3a4430b98d8a5b22337bc386c2fbf15231080ddbe689c340fa4ec7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `378c52c85174362699c233cd4858f64fa60c7ef3f947da9f83bbb8d37dc0d56a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `40ecc3187688910567e5d44869ac571d9ad5abe10e937e400de87a4b2b8e3091`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be011145573fdbf28eaf42dd5bb53b0b68422d29e8218ab12372b75799656a2a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c50912ff7a8bf7f5deef23923c4ca3779ca6443b4e14f23e8e61faa0f1896c2b`.

The pinned method accepts an empty write and rejects a nonempty write with the exact directory error. The control checks the result and verifies that the passed bytes stay unchanged.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
