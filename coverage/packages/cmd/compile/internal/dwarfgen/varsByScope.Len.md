# Independent review of `cmd/compile/internal/dwarfgen.varsByScope.Len`

**Verdict: FAITHFUL**

The length is the number of variables, including zero for the empty state. Adding one to the count changes five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `860e42c09ccce8aa4cb09d334380ebb0bc232e7ef8c522c9a29934bf8b856afe`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9303ec64036149c7e8b14065b042f982e2dbbf89cc6a8a9e3eb5ccfd50e84e4c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb324dacd4e38a4e88df02362abc597ed3e47056c834bd6313213abf8ee2de5a`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `ffca32b79830f42690e32239ce5cf6ba6ab1672befc03586b7a259d36236a39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5611375cd0d9375508b7cfda8880fde0a6b7fa1138950c408bc0f9bc68fca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa08046c1510726d3384a89bc9365f83d71108787f412c05d763338dd8f0892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7546999584091ea9b0d4d914a7b2c15d716b0ddaf71cdfc37f34eb6790bad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c91b165247496610bf2e1f016b9fe57a7ced73f71d6f8021f72d02192e2e5cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800a5ad6d39b86e776ae7652cf61fa09d8fa9b1488019de20de3a4f1f7bf1ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d696d5a6900f8e01b2f445f3157758b2355ad86ece641a5509fd6055baf55aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d88635513d2499967296cafe8b33a2ea5beda61edb5849dae73fc9a37e8144d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ab1c723b4045715e445b9aa12d7b654f0a94a1c16bcce8f594b6b72284735b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013e74fa72c7a88247f3b5d7a4a1bd8ee9d1633c5ae277b578d1373c730ea5fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ba18ed35b4e008f84d9b0a40c4fcb2d0db05fed3e992c2c06ff68f34bf6b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `586d4ab41a46ed46f3ee17b8130bfdfb1304a481e4e8fd2d4ff35b26717a89e9`.
