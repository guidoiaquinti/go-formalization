# Independent review of `encoding/json/internal/jsonflags.Flags.Clear`

**Verdict: FAITHFUL**

Evidence SHA-256: `d5b5103abc71105b4480e00abf0d4e4a2092b7bcedf51798e1b61d5e52b828b0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c10001b091b99f691825dbbc86febf28d4987757eed3f4a1c0f0422de40b25c0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `32e6d481a9f4b2547c17f337e1d1bae601bb9565b2abdf70c7c603a49b1f0208`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b305b18b428c427e1652ad0073f2feab817e637c2613ba0dd54178a841323284`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `726e233470f08306c3713c44989a43bd477ca2dfbf34d066240cf13c20a1ae62`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `35c99c7d4e71393d8d9734b659e293afdd0154e061462723de4d3e69cc6d9022`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ca86e433be59a2f8fd7e842c29e7341dc1ccd6b8327f07030e91906c18e1ec0`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c0e14f398ae2a9f58cf193790fe2adf23ef91a954c4f75ed636ab005b4899db9`.

The source clears all supplied mask bits in both stored words, including an explicitly set raw low bit. Clearing only the values fails four fixtures.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.
