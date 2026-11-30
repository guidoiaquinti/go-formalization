# Independent review of `go/types.MethodSet.Methods`

**Verdict: FAITHFUL**

Evidence SHA-256: `62b19769f53dc4ca4909ce7ec13da66a4b7b8ad23ec8627f28aff661312fea2a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5ef96b94c76eb5b7e2d8ba435b20f21cc094509c603ce1d1fff6d1c51fa47ec6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1db16180a26067b671a1663aacacf1be427d56006da46646b804702eb147ea40`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `68b045a1372f55532dd1433a8c3b36265fb2ff2584b6f270c55e695f236a40f6`.

The iterator yields in stored order and stops when the callback first returns false. A multi-pick fixture distinguishes continuing after the first callback. The nil-receiver case checks failure while running the iterator.

I independently replayed the exhaustive pool of 9,409 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Five fixed Go and Lean fixtures distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/methodset-views/review/main.go`.
