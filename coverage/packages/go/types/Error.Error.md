# Independent review of `go/types.Error.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `e0606c63161a45a5f12e1c6d09644ea59d791a14ddee84ff349e5c7547795d37`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca822f9c05dfe6946d2d7d6a92263d49d0a3f75371109a967e5ccb43e193a801`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5838cffb8d14bad991c84fec003da52cbb6d989bbeb0087db1a2535055d1bfa0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c440eb77284337d4159c1e5f59e2c8cc03bacb86c229f9b6ab4b986834d241aa`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d1305112c8462eed2c7c037b8d19a49f06c66097a6d5705ba1f8dc15a701c80`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `772a22fff497253277a6d3b04fcbfecbc4d5045d9e6262e1c785bf336bec4667`.

The source concatenates the PositionFor result, colon-space and the message. Fixed native cases distinguish a nil FileSet at NoPos from a nil FileSet at a real position, and confirm that a mapped zero column is omitted while the filename, line and Unicode message are preserved.

I independently replayed 96 fixed and 60,000 sampled position cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0. The family control passed seven fixed fixtures and distinguished seven altered outcomes.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/error-views/review/main.go`.
