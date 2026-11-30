# Independent review of `cmd/compile/internal/dwarfgen.rangesContainsAll`

**Verdict: FAITHFUL**

The first matched child is skipped, then the function reports the earliest failure, retaining original parent order. Testing only the first child changes two output fields.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `73024befbbd9b35d4dfa7014e5d997f48cdf292a194307c3800d978676ddadbf`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `87a82797267b185536b068bf861dccd0c906cb8abec50923bb106e55df981b0e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8580a27ac0c0797144023203bf8c5ab69de5bc65e417e8bdd90d938eb5d7073c`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `8e126607e64a02da2d2c9d8479e6ebd923c305a9b4f235810334ea09ae032cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a9a839c5377b3bc70a42de36283826ef7e906cba80971c55df6b50c22a00327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb1ee35a48ae21aa99777ab1c6c912cb2b40115e8d36e8ae34cf37e2d273a896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f9edfc1d62306deb59662bcc6f91a4f81c70daffaeb1e49e7a8471d6df757a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115f9eb2f69ca95a8fc30443a4b4d899b81fe75082d752c5d38c163496c75cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a0f90c265bde57ef13faebc297d0a3450b42c1e0249aec602839abf6a5a55a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b6125ef27974f1c4e60161925f8a518c9f9c609ea748fe06f3f3986e0644db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a5df860847cefb9f42e947e48629c7484d33e1300261629e32796b8274bb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71406b52c624e8d5a8777e879723b401b4af9c703e6a5532943454c365531c79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a279afc3e81c839293d67a470d049ff9413a13bc5e3dfacc2ffeb0972daf1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d7f52a215005a3f07e93171ce0c7c325c8d6725687229cdff7257d5bd12403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d13bd7d064bf4f175a71fc4055395a139448a87edcfa61828d000953816868d4`.
