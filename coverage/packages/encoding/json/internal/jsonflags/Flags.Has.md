# Independent review of `encoding/json/internal/jsonflags.Flags.Has`

**Verdict: FAITHFUL**

Evidence SHA-256: `c37261b34731f7239f3e73ab089e7a1f4f7a1e74835a5579c76617754dd4166b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a5828536f6ac458503dea957456673af7ae818141ccce59138680bb24a2080a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fc21fbfd51beb2c6eb580cd9047793c9e14ca2f009b87a4b375ca0914d1d4c67`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `82a636dfd96287d91ab0e2dcfe4c06fc711a3eac70be770c98893d35c99a67b2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `93fdb174457573c9e782439be2dd8e9d4ba38bfe52768175e7387a1f3679f33c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `81ca5c01ed2a02ef25c0cdfb917f7080f06256a5fe1317f71a97c4e37432a941`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0467fb4cc8e43375e1eb0a0de5e5ff77f998af8724a4c757aa4bd2dd44ee920f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `99d3ceb9d17a92c7df705c5753316cb4fa3535f23a35fbe2b5bcf525a3cb708a`.

The source tests for any intersection with the raw stored presence word, even when all corresponding values are false. Using the value word instead fails three fixtures.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.
