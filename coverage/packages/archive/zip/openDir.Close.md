# Independent review of `archive/zip.openDir.Close`

**Verdict: FAITHFUL**

Evidence SHA-256: `8f6aaefa64d1004f8ce15ee9e80b619a0f0d983c7f50bbc88666bf593475688d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3bd418090a774d27a91d97cec34f615d8b9cb204628acef615b55d3a52bd682c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0370aeb4f6d6c8413b2313cf2c02fe0213cc1a383e77d5add3128a5522d2678`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f3a494db281103894312e9de534f08d64cd92ea98a4db9b1539664aac907e96`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4e7d7b8cfc1d09edbbddc50717c7eef51e9a38f16fa4bbdd44ad77f8d748227d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `babb81592796ec7fd99ea37aecd5135cfdf9d9975f5ef11981232fd843911a37`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ec6882fb172b1a5d51c2974ccbdab31cb0c9465e9320ca61b2e4024a363018c`.

The pinned body returns nil without inspecting the directory receiver. The control includes a nil receiver and distinguishes reporting a nil-receiver panic.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
