# Independent review of `go/types.MethodSet.Lookup`

**Verdict: FAITHFUL**

Evidence SHA-256: `a57c2d49e14d8f9b8d6de8ad4e9e8246b03372b3b591c97a4046d6af24686f36`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7d61a124153eab776a845940662543fa253e4f233468e81af9bf8c573d5b7dec`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aef44439b7ff56a38738af8e7a4215edfc366574700209683ae7c60ae76ff554`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b4ee180bdbb67b836b52c54ee9b6b4708c3fe9810ba88d5eb45cc49b497fec80`.

The source performs a binary search on the resolved method Id. Independent rows distinguish same-spelled unexported methods from different packages and accept an exported name queried with a different package.

I independently replayed the exhaustive pool of 9,409 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Five fixed Go and Lean fixtures distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/methodset-views/review/main.go`.
