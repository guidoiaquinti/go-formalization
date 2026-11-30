# Independent review of `cmd/compile/internal/dwarfgen.varsByScopeAndOffset.Less`

**Verdict: FAITHFUL**

The signed offset breaks equal-scope ties and cannot override scope order. Omitting the offset tie-break changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `76797ac209d78380e1fd53aebc18cd4b66194947877985213e337151767a1c8d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2add21ec3010c4567744622a24d718729b9e0afeca50deec69b5c7fd22a9378f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da9f6b6ef191b9ef48c03c0297d05eb944d0169941f9dd7944d5f48e8f326318`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `febd74a2d152416d3b24a41e09c36b725625b77fd89a2966999bdaf0eadef837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a9208d4c406fe4b3cccc9f24505a6a60116374d5e98568a7d43f4f5f4657a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `560e03dbf4e156e7e909cfa09bb5aed365552363af7a74b4b9ba464cda045444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388b10cf201494e5bb997bf81b61b291d520e3cb7a4a893d52ab5feb9cba0c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b796c6cb84ba2407d0c7a31b7966eb7afddc9df40d7de005f26867ef8372a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417b0692a6e71d9fcacfe96b4d80a18c3bd6bde4ae37a14158c7a05ad4c8a601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2e59bc2fb97f5c4e0220efb370fdbe554726c04ca98852e0837bfd3bc2bc809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1180b670bf345ff7ca7d8a198b91aeacd6b3ce158ed6036192ce7bf21ef486f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b924ae0aaf3a492c1dd7ab15e86c62bb75d164d4539f3f788b930f7f43d9f7fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff0d466cd3ad41a2fa4d939818b7fe9c296cad8a19b4a052c618f265e53d049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8374582d61719f61f374c25827cbdcaa5cbe21b0192d2604ed1c0500710097bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7317e5eb67f7d062d136f0ba6d1de0829fc051f4bb79cb611a25ff1011885f2`.
