# Independent review of `encoding/json/internal/jsonflags.Flags.Get`

**Verdict: FAITHFUL**

Evidence SHA-256: `3ad04fecb6289335eec5b1182f32208f4b142987f202603a4cc7ea6eb515cee8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e80abbeb4858dc060d48e876fd0409fdc2a9f5c5eedc64f08afed737b3083958`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d7d29b4cd3dc729612c141cbf1a834fd2ff8092b03e450bd1ee536ea6de09521`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2149bbaeadade1e6ce8bc00297a7c656778bced99eeff08887cee070d8954970`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e2d1bf9744e4da3ac019c7b17a74c0e38bacf1dc38515da19f3df4e721c9f85b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42d850b0a4629e1f54cbf7d090d5bad3e87735742225bbca7fd8d3461b9d8356`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1101ce9ff2bf799aae94e7925837e26d3743841525db2bad92d654059779a94d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7e08e08a26c4165eb6ed79fe95ecb3c65bb681c7e301f5d5003ae5a4b218dc3a`.

The source tests for any intersection with the raw stored value word. The comparison includes raw fields, so a supplied low mask bit can intersect a stored low bit. Using the presence word instead fails three fixtures.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.
