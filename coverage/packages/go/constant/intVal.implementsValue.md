# Independent review of `go/constant.intVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The literal control preserves a magnitude beyond int64. The native control checks that an ordinary signed integer pointer payload stays unchanged.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `b0e09da9c745a91c166ddc83b706c213fd1c805f4a14ffdc0d996e6a96ac453e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `8a500c782cf05d2982a082242ea2b476673a82a9496555436de1fad0945a1c89`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `1a7b38849a586b2ce01f738768dd71e3e34e42d17ffdfdc2cea8b564a026c6de`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `00d5e9b749c09f209703ff7d18007f49e5adf6d93d052fe74a6cc59649071957`.

The marker does not dereference the wrapped big integer. The Go fixture snapshots the wide signed payload and verifies Value membership.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A changed wide integer was rejected.

Previous fingerprint `f51490794197c9cae2c0421b845319f329abe6a3cb38f88d70b4c96d2dfe2e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f23aaf881c326f159bff97bfd2bc014a849ec3ee5b24093abafdf7b2fdcada3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e861fe5917bc95ccf58272d72dce9ac8ac41d2398209bdb3c9626d547d9ffd1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d53fd5892e8da421b28078ffc6b6842b1d40aba607caf3e0c9d02eb5695cb96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221bb8c69f8bcc46855317094f1fa1b9a6b1187a405d5607ddd18491f19090d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb1799346be4bb36c452fa9863551e599b754f397a96c10ac80a349bc26755b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314adf4234912bec431035f007c0e3b9b77b2918154dbf9ec992917bbab6e9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8632e0822329f95e27cbf879facce0e8968f41845f0209e900dc6b37bc09d2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de860c7b35721b2e66d6687c71394d177a7b24c4830bf226786a0599e9738ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffaf5ff301be939c4d965ba667daf5eff00611dd8feefb6789fddac3353f015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba1235e91ae26ffd6256cc79682f59350530b90614a1559a34f7f74a1590a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f24acc8a32b5f3c77e8c4a18677e0f91662b9802ad401609981af939e04af9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488d4787d2bc62e7e06d68996b5e00355b4f02f69f04f26e8d75f696905d0f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdf5b68551246b14c2f5e4cad4a3a557650274e9adc223e1b39a8e8cd48da99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dbf8868122e03869cad9d65d41f16f02af363c8f1c27f5eb02cdbe14567d03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1736e1023a9ea1196f73df50bc4123fec08704cece479b338f77d76dc767daee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb9791b0c0f13e22cca9774d38a1832943df49edb714f4650e0cebb70711a32a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6561488d959e089168e4d3e78e69c8e0317594777abb5f3c1f854e26d56c81ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `523e0d69fdf3f92beffbee8f527b4a51aa1a6d30f773794e0a0b805894728f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b4d3b1e4a00ccda8ccbe977180a7ea5da8bdd0d3ea49b3ad38c19d0fa70914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f83541c7a275e19bb1847d37d19dddb68af53e08c729549cb55ba49663cf90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4506be5c7283fa9b5dba2880f9094b92826b303179a2c006e7468d8e95e1c51`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
