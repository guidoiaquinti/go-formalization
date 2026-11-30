# Independent review of `archive/zip.openDir.Read`

**Verdict: FAITHFUL**

Evidence SHA-256: `439491d9884e28018217fa1e64b76203b61596fd89d2cf29378ba940b5f9b146`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6ab31b79f4ee3b3364f5e35e8cb766ccba5a3b4cf6d9402088c787523bdeb27f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f61938a5758eabee331fd398e3738a999b849269610b3acd55e562c6ef6a85ec`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf07b2fa1a543138aaa9fd2cef9467b5f76b339affd2dc621ce1943ffc929222`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b73e53494526059d732f0c5098acaff757743e156f129c5c741f7f61b029ce62`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f8bf013e6e6e2ff0b558843b2bf775b588b93e9c24dfc1c70d9983517115821`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `185927cc4e73e950d521f02c2ff3f3f7ec689891c91e0d64368778da3b7edc23`.

The method reports zero bytes and constructs a PathError with the original raw path and the directory error. The independent fixture distinguishes this error from EOF and observes unchanged destination bytes.

I independently replayed 1,080 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Both implementations agreed on all rows. Six independent fixed fixtures distinguished eight altered outcomes across the group.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/directory-io/review/main.go`.
