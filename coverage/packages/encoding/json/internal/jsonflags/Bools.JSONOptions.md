# Independent review of `encoding/json/internal/jsonflags.Bools.JSONOptions`

**Verdict: FAITHFUL**

Evidence SHA-256: `ca3084069f9d6faf8383a635093c6245a863dc3d7fe453eee210bcf0f6ab7b40`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d3713040e47c12abd053eb15a858972e80e70c95b4d66883957909d07f40f796`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1804264dd234d66929edbdae54411f168f1806e74ab3dd830b96254b330c8885`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0b2046fbad51b993eda30581229b7930b132c393dc22b09c8d91cbc86b808e2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e3632a7c5ab5e4a41e967168f4b748fdf3d5b641e6dc91ec0c81de59179648ce`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbfb19da4ea26722d244028766943d7bdac6c4076b528121d9aedd8294ba36f0`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d2dde44dc676f5d1e8dcb29c039284afeac96161c22fcc858969ae5f2c867b8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4cf620c5d97803c96be71b7bf575968d7704a3d4162b0ea85690194205c63ed1`.

The pinned value-receiver method has an empty body and accepts the internal marker argument. Lean models its unit result. The reviewer asserts the exact method signature through an interface and runs it on six words including zero, bit 63 and the maximal value. A marker that rejects nonzero words panics on five fixtures; the pinned marker completes on all six.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.
