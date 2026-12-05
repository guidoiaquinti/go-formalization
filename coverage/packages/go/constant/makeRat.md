# Independent review of `go/constant.makeRat`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Make.lean) · [Comparison](../../../../difftest/go/constant/make/check.go)

Evidence SHA-256: `c2a594c09d3e31cb3a3651da778ba5d641b594c1d68fe565ed706450d3b3dcf1`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7c284310d56d8399616f3616926e130dad21b5126fd51ee832686a83511efc89`.

I checked the rounding helper change for ToFloat. The helper is now public within its model namespace and its definition is unchanged. The Make evidence still exercises the same cutoff, round-to-even and pointer-retention behavior with the existing comparison and control.

Previous fingerprint `17fa362fd6f56a6a9cec3fa73335d91bb2495da4bd7251802abd7b239d767eed`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `517e528c31c327f8ae5e306bd4cbc70d1936092dd095666e19f3d52138147155`.

Go retains the normalized rational on both component bit lengths below 4,096 and otherwise converts with working precision 512. Lean rounds by quotient and remainder with nearest-even ties, and the Go overlay checks both component cutoff directions and pointer retention.

The current replay passed 253 boundary rows and 120,768 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 10 fixed reviewer fixtures passed against Go and Lean. Cutoff and rounding changes each failed two controls.

Previous fingerprint `a751559ffe774f138de2b96333c62099d262ae2fd2360d55ac1443b7d88acb99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0b6d6b599521d35de49f701a6441975a8b622964d4466ebdf889d457ca1afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b7e3ceac103b44df9b2e87cb0cfcfb36cc36c7cc709acef4e9ccf966b5d692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411af447423464ccb9d52202c588ae96ea3235db1c3b3cd0314130972655a906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e335491073de1e6bf6cf1c0cd7e15ccc927499ee959a0ea17d0b001b4a7f67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c0269e5146baa9504147ca720ee60c56e67f47349fb59c0c7be1cc10563bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2aa9abfce930b5dece6e0c50fa93c058ed7c07561d4363418d3c03ad14e3e38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59bb3791df37d6fff3de15c9696e0e1b91b284794fd4a67827f919b0fcbf887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2784123499e8602228596e805a0107e626223300b15e5faecd575dc4569e4c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16f34c3a8252a5ffa1ac1fe1783d2779877727f27fcfa1fa15135c7a5b60833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e23fa959f0e1225c65e1080721292b4018f34076b3c055da00478ab48ba9d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `014d22862418c37cb8c7a99ea86b601fae06c79760496aef41d1b778500d0ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e395fb4bb23082d1335a98998aff1c414ea42615fbe656e8816a5b22fc1cecfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4951f259c254f5ed42e93e2f4a1c96812ad58c351a24ba91bfe434e9e474ad5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c1ecb872875a66a6b0f0ea1b932b489a5c3f34799b2808fd7d4f8455945a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07145aa1c4f79ed93cd1107b745e5452318fe4b9be9b442121a7534b4afd2353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5748c004bba64678c78dd9f7a762829cbfb6badbc38f709c6d566f3ffe3ef471`.

Preserves a normalized rational and its pointer when both component bit lengths are below 4096. Otherwise returns a new 512-bit binary float rounded to nearest with ties to even. I checked dispatch, reduced numerator and denominator cutoff, nearest-even rounding at 512 bits and signed-zero normalization. Native records verify that retained integers, rationals and nonzero floats reuse the backing pointer and that a negative zero result is positive zero.

Pinned Go 1.27.0 and compiled Lean agree on 253 fixed rows, 120,000 sampled ordinary rows and 768 seeded large-rational rows at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal fixtures exercise 4095- and 4096-bit component lengths in both positions, half-ULP ties with even and odd retained mantissas, integer and nonzero float pointer identity, canonical zero, and a typed-nil panic. The controls rejected two cutoff alterations, two tie-rounding alterations and three identity alterations. The claims cover the registered concrete inputs, finite binary exponents within the tested range and exact dyadic input floats. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/make/review
```

Previous evidence digest: `331bc28167ae4dc8e309f6c7aca6e8695cbd365f4c701252187eb10d0a589b1c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
