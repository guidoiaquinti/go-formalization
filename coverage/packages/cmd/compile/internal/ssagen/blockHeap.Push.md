# Independent review of `cmd/compile/internal/ssagen.blockHeap.Push`

**Verdict: FAITHFUL**

Appending preserves pointer identity and reuses storage when the visible slice has spare capacity. Always reporting growth changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 564 fixed and 60,000 sampled cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered theorem pairs. Six independently derived literal fixtures passed against pinned Go and Lean. A temporary fault build failed as described above, and the restored driver passed again.

Scope is ordinary initialized in-memory block heaps with four signed depth entries and valid indices. Native checks exact pointer identity and retained backing; Lean tracks opaque identities and the reuse predicate. Capacity after growth and compiler graph construction are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ssagen/block-heap/review
```
Evidence SHA-256: `4db9620d34178f45506b9b9aad08c5ebec808b96568aec2fd418b7abecd918e6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7176cae9db96ae6d9b28fdc31ce9d63b530ec95da9438b1d6b4612641e2be4d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `12bfb118981fc7dc0d15ebc1fc78b51fbecabeb1f126050b37e2ff13ecbde1eb`.

I independently replayed 564 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `6ffa5c958fc8187fcc285ab6aa2d6970ee1729a29beb364e13e8d76ab8935801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1fd35073627f3b7e65fc238aae03cd7fbea0f88a2dbd49ef512cee0ec93523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `608426eeeedd0c0ad1201e5e0559e765f5392fe9232ae725d059dc1dfed01129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e1781a8e686de58705cf20fd52c9b55f6e1b55d0b99e16a1df4e1a4317d328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22c764efb2dc8d54b6d109a55382137158baeec7388c68893afe90a58b2b7cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e54710985de1e904345d1d3c2dddf39a5da5e0b7bf80d8f9e5e1a4bfe3032c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462d82d7bda8fa37e53eb1d30a6499100f28cbdf3d292baa0cbe01bf3286a0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a212215d938bbf92b58c108da363c9eda31509282d032b455d31a4315baa21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca01f5ef9c73c716d34e38d1d6767e9ea8b2e4b08815f96daf838109273e690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e2045568f17e734d85160c1a42d2afa10c6690accf9f7f2c70f6a5cebfa1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f032fbcd114ffd8a1d5ac47a61619caaab8548036b23e1fa6ee37954ab91f497`.
