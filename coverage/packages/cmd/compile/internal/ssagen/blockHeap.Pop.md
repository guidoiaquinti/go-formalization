# Independent review of `cmd/compile/internal/ssagen.blockHeap.Pop`

**Verdict: FAITHFUL**

Popping returns the final pointer, keeps the original backing including the former last cell, and exposes only the prefix. Returning the first pointer changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 564 fixed and 60,000 sampled cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered theorem pairs. Six independently derived literal fixtures passed against pinned Go and Lean. A temporary fault build failed as described above, and the restored driver passed again.

Scope is ordinary initialized in-memory block heaps with four signed depth entries and valid indices. Native checks exact pointer identity and retained backing; Lean tracks opaque identities and the reuse predicate. Capacity after growth and compiler graph construction are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ssagen/block-heap/review
```
Evidence SHA-256: `4e4164626e2c54bc74707b860facb9c3f0c8c835f43025c198decb789fa185ce`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `abf63f26f01f15aa9cc262681819dda452b1755e1edb1119a41c4c56ea184d7d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6c99b68963fe9898e5ab134f1d48192a27db5678faff89be0f059dd3b9dabab0`.

I independently replayed 564 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `8f2f3041ed0d48eb6f24548769ba083a401b0f799c9fb4f41483e49ff13055c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `978fe8f09d5b1c1ae215a4e2054dd1f0daf11a5c0e8b40c7093051a2c7b9cad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7db497843d158514ac2654cdc5d35d038ed024b8af5545590d2bceefe57518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36b9da527d92507d5c8bf13e88ea77abe798e3d6852dd3a0effa9bd34904c696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4422d5ae578104b1c0d1504b74a5321cfcc2425915124e4c017dc9553bcde7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9df397de90ed10c6fd380cb37a6713a0034ef6c18bad5388742fa4f01a8c9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b6640a3d1196fe609de59cdf014b461e7e267cf8b2cd11c85b3e8160534f3d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a020af037906864d62268237f6a0a4efa51353f425dc6cc53b28be2fd5ca505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353119c4ec302ef41e857ee9070a341fa3dead0df22d0758ae71fd79045a9fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4d41a04e888fda1700398a26f5dd56d1d28d8be7b63ce18b9cdee08540ec21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9d588b70d2be957eae9cba07961de04d753b988d1ad4f506acc505bf09b6285`.
