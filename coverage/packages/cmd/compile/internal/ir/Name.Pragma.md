# Independent review of `cmd/compile/internal/ir.Name.Pragma`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The accessor exposes the stored unsigned 16-bit pragma word. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `6828d1413a1043aa3a73121910aec8a3ead23988ad3aca1419540907473bcfc5`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `1819e172ee9a126c3a35393293afe67b79ccf689af57dc16f018bbaf1e3303a0`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `20566f86e6e1a7376b379db7cbfbc08b506dc87a07b7217bbd5f37ede30e0651`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `492a70644aa1593b8955f152fb7de0a33542fcd126691f8452092afb5c508415`.

The method returns the stored pragma word. Lean projects all 16 bits and the native fixture covers every stored pragma value.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `2fd575c52cc48d3aace29a838fe4cf387d9c8956b021df387474eb473858e164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7bea686c7d34b76304bbb0628c61c6bad32d4202d939a2258f57c384c6ef644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafed39e7b99ec2f4a6a8c4efc414ca4e4fda9baff8c04cd136a5284307de379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `453eb14d8996762319fbc8cc88de3cebc062d27aaa315376bb629c5576a7ecc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19019d37809420bc1dc62654746dca7eae91a4028dede6ffe255a68196611452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f26954141255e055ea3c1b94bee37358bb1f336560f55db32ae7b212efeea1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30321c19456848ff756c48bf61366e9d534db480c64aa1f88e2a66d34c250af1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
