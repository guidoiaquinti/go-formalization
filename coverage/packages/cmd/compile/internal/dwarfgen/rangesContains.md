# Independent review of `cmd/compile/internal/dwarfgen.rangesContains`

**Verdict: FAITHFUL**

Adjacent parents do not jointly contain a spanning query. The diagnostic lists parents in their original order. Looking at only the first parent changes three output fields.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `1b3be25de27afec1a787a35286b0b50c432136a67e72fc046d1b3b0376ed82cc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c11fc4c5c60aef2b80c9f18673703544b19830d076d6bb5acd4e6be7be25917`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d179f33cbb0b782cacf8dac74454985534eb21eaf319f303289ac1e76e02b956`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `76912727febfde34f437f14da8cb653d65eeb73879eaaea4d7020a22163372e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d9536a9308f45c639b7a860e3fab4112577c480a00684b16bb7df2dd2063ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d61f5620e6a6a9efdc4dac47cb3304f8cc57e37290e39a24e444ebdf4ba3634d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a352edb758803b5c1878ec89f079f789cb12fb310b2d84a4f7640fd54d1a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191d242f767b70441bfdc91b250ad113ca8d038959fabd5ca7dcb2d93bc147cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d46387d01da6e98eb890187940b51883c5a2c00626d0d9886df1a0615e10e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54746a8b4d610aaf7d2ad96d113001baeb6cb9606be42ef6632308fe2eaf9a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7ad8e4a0a8412458053e50225e545b2a2795445a97b8145f9a93a5bf4b79c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e317ec0e436eb6309e266985bfea1a2a1ec6c7bc660eec1178133ddab6ccd27f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238ccfe1f562c0708af9c76bd54296a7346815cd2c315dbd8e901fb14e462f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04185647d503896a3707a5b9a3fe3a0e06bebc5b297fe841d5b8dea0a9761bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b325e0d7a9453ad7db06a3bc469379ab19268b35595f54ebb1ce1b0d46020bcf`.
