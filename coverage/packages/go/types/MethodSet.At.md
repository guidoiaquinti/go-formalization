# Independent review of `go/types.MethodSet.At`

**Verdict: FAITHFUL**

Evidence SHA-256: `345d440bf77d0c505251932390337e64d0c63b1c040e1ab246b1a81e94c0b36b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `44a44fc7b4f30b177f528d8b1d758bbe9a6c015fd8b3f2110199b60bf9878825`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f752c72d89739e661c7741f99d9da2f08f862ecefeecdf671cb6b68f4beb34b9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9919889405526e19183b3fffe434addf20ac9de8b9d6277864f018b941054e91`.

The method indexes the stored sorted selection list. The control observes the original selection identity, and it distinguishes invalid index and nil-receiver panics.

I independently replayed the exhaustive pool of 9,409 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Five fixed Go and Lean fixtures distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/methodset-views/review/main.go`.
