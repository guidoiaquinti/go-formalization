# Independent review of `cmd/compile/internal/dwarfgen.varsByScope.Swap`

**Verdict: FAITHFUL**

Swap moves each variable pointer together with its scope and preserves the stack offset. A no-op swap changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `1e478289c6dc03d4926d312e92c7c43890de6e59c40f1634d0defcd9eda9ce18`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3391425d36936e3deb2f1ec66c66d311c6ca2211638fa571f7ec0e1ed45d5204`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `260f843c6d54f39479a1313cfa5c8fe049bf7be5d759414142380d64c3bc5a65`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `ba7b28b9848df4cc03eaa941f6d5309b6f3b9a91b4beb4c3964c80e6ef43dbb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e9c24a2b5026ba7d42778b12b0befd5613067d76a7db46c2d81c2c924b871e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e644a0d11b6489ca44eb89a6f0f4686e18b8c7c6aca2e04ba623a59c230edec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719d9e9730c66e4f5f42e8660ef01a1d8820422faa174cb97ea041fd5b685c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0ad305edd3e611589fd5d86ea4320ab1e05b5e7b9f3ffa54b69376491963750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `894500ca6ce5610208bdec0c0eb3853bb8ee1f5eef164faf3f8c10f1f826d5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bffdce1c13a341fcdb34af21436ea728fa3bf0396d1b281d2734fd7c19a79dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3d2a9b53076dd1af4d329917674a3260fdef9cb3ed737a277b051e105a0ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31fd961e046626d5ca6dbb6df466b14d6ca88196748a642eb9ee50e1ba29fb3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6bb441693e8e69a114fab415c21246c652a17b7e40f8961dae65b6e6e3b430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c27f16860d925862352160f04259a3bd5afb9ed61ff5a7d2fdc51f13434b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01c0f5ec5e7853286d644fe86cb1fa7af5d97a5cee34e0d2d283d57de53b2ad2`.
