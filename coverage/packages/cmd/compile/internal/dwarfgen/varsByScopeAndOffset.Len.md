# Independent review of `cmd/compile/internal/dwarfgen.varsByScopeAndOffset.Len`

**Verdict: FAITHFUL**

The length is the number of variables, including zero for the empty state. Adding one to the count changes five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `5b15e1d10ad2504497e31e646985fdd03046dd77d395d641c0deb8778197d63c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad7e38650cdc160bc7c2e9ac5dcbbd8ac8bd762791a934e92b1565c31758937e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b75a1abc97a38fac3c5cd0b51d83c139b8a4ad0725b75dfcb3c09d426b995982`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `3e0e4d9f2daf82ea71787617df8285efd77c8ca3a64c8252aec91d300bded300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3563e78d2f35e878a32dbeef563c8bb654fdf23266993eae1d89a67dbdace8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `225e74fcb9ee49bb8ff7f8534e7cb60e457d2fbe2c6fee276a5517c26a9f089f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d1377cb2f183d8ac372d21239a964029536df8eb07bfc0df93eee951cb6222e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ef532e469763e5d85b0b8774f5046b68bebb338107c2b7c32ff81f59e8327ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa80ef3beac540f710cc7c4b5973eefd5f35e03482ded4b30c408a8dcaea8974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d9466c7f62965b1f91369060da7950734a560583750e878661bed89db0fdea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3778b6c5c7235dbd27e870a1c5d736fc9027af1c75978761160b6b4f4ca090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1cbec9d8c7e005c7c98c40e1e90729e72c9b01438e667771b63089fc13a6e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c944a9b81afd48cac0d633488dcfa0e34b5568047e138eac01af944113eed207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e7ee18abde62a81f10c186e8e7658709aac0c5fec495f29d66a2c52cca03c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26717ca39e7a99e21a9d811ad12e1275b7af8f8048cdee3a397e7524d6fbd1b7`.
