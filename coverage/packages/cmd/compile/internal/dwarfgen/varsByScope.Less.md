# Independent review of `cmd/compile/internal/dwarfgen.varsByScope.Less`

**Verdict: FAITHFUL**

The ordering is strict by scope, even when equal scopes have different extreme signed offsets. Using non-strict comparison changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `556bd53f7405a16d867fcc6670315c12c07f64017480cad0e24239ffeb464ab3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1bfe97eab14eb6e7683795914d40d6331a5aca94d984f3891c0c9c16e3a1fe2a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `17daa1abc2af92b5f60f8a7b2f868edbaddc1be976a585f33d51e3be3ab9bd78`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `11c45307cf90f0ba79a8f3ea5d8ee0e1e6a734b9bedfd4342ba0c88da7a05662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81cd4a3741f0edbd2cecd46ca086695594c94d37585a59bbbf7ed33656c84d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3d273340200c005eaffb4c21128aa044387f83161a9fea7058b5dc01e5aee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7470a26e616064a12997ffdc1d69192245e1219e94ef40a66ee6667738adbda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67ddfd6fdc7dcc1f2ecedd1cda98bdf800171b01f8343cd2ebc282d8ad6cdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8a17a6e3a5fc95dc91a7b2b4e686aa8feaab1cd63e151c64b52868804e3ce1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c18abbb5fffd38f877e5ebed99235da7561586253700b4b6759b9eca877db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ad4a35261c4acb4fe321a9cdb42defcea90fc070f5c0591176f5c3c3af66c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087afb6dc8bbbef0da2fc5534e90b5649ec8cb3cb4356ca724536214b260f3f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7a539cfff2aef106f149f00a877d6113ef421902d44942ab7d96a95ee3a4b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63286f3f9f9115f9d792fa21714b2a51418df3f8918d2027b2d4e0e4de069c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed4ae2934b5bed09cfba41c62523de4a9c29f6cd0e668ddeb390186f0d252b0`.
