# Independent review of `cmd/compile/internal/ssagen.blockHeap.Swap`

**Verdict: FAITHFUL**

Swapping equal-ID pointers exchanges their distinct identities and preserves spare cells. Substituting a self-swap changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 564 fixed and 60,000 sampled cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered theorem pairs. Six independently derived literal fixtures passed against pinned Go and Lean. A temporary fault build failed as described above, and the restored driver passed again.

Scope is ordinary initialized in-memory block heaps with four signed depth entries and valid indices. Native checks exact pointer identity and retained backing; Lean tracks opaque identities and the reuse predicate. Capacity after growth and compiler graph construction are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ssagen/block-heap/review
```
Evidence SHA-256: `db5ba8895fe8a54bdb52cb9bc2d8c25be717e0ebd168deaf60934af0d53741b2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c71f8798453c0e09186df5e8937c7572525a4e12e0f19dc1ae43264a7f5f1a57`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1342b595cda4ba04657e8c60abb1b90a5ec9d1ced12260d5d61a8de51fcca121`.

I independently replayed 564 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `23fd81e25f0a80e8272f0f8121452a6e1dfade6ab97bf83f9ffe5140a502ce17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244ef4c5895649fc05b8fbbba9e0c02a093faa302d103595f0a5c0f51be0d857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb42856e20e42cecc681e13ffb9efd8f99a67592132c4a47450d37ed4379f5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4662c457194773f976ee6bcfc2e7daf4b5eec6d03f01c6d9aeeb54a024fa3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756f8bfe2dcba9b6bf7ae3f1ab41bc5e6fa1b8154fe94563b32207db12c23db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c18970499789d523a9de0ce241375cbd9cbc94f6828c3741989eafced4d366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b72eb3568dba2dde8e1b85417d7d764b7feb33353ced137555e975e22d75afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c1fd6f995d74eba8e59a72f56280c621332b67fd3b72c7c760bf016b6896f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f025f4418a9efcaa2bf1bc6ab7e8a4baa36616a4c4010d4cb98663bb02f2a105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e0c8007597581233fc5dbc49e7ecac1ff83a86c6e1c1819d24e0e4a3ad274d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2756e3dcda6b97b177fc80813c4d8ab66698fbf20ed514dc4fa37c01d278473f`.
