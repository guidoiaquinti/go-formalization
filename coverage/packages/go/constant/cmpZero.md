# Independent review of `go/constant.cmpZero`

**Verdict: FAITHFUL**

Reviewed author commit `bd7bdba` against pinned Go 1.27.0. The independent cases distinguish strict and inclusive comparisons at zero, negative and positive candidates, and require the exact unsupported-operator diagnostic. The scoped Lean theorems passed the axiom audit.

The pinned comparison passed 5,292 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject nine incorrect observations. The scopes cover canonical integer and Unknown shifts and signed comparison inputs representable on both 32- and 64-bit hosts.

Run the [reviewer control](../../../../difftest/go/constant/integer-orders/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/integer-orders/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerOrders.lean) · [Comparison](../../../../difftest/go/constant/integer-orders/check.go)

Evidence SHA-256: `7d6e950df485c74ce8cd24441f5df5a6b2eadf11ba66124d82b9e2458d3f0216`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `8bfa212a91beff1b2413548f59dcf60fb7893d2bfeea76259629bae4a7232ed3`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c757695d3597323e657c08cd8599cee6d0e711e0fbfcbff236f3356cda6df38d`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `c4edaec0473c01e82f8078c6b5fc374ed8f879c84c7fc50dea54463f01c6c045`.

The pinned switch applies the six comparison operators directly to zero. Lean reproduces all six relations and maps the unsupported token to the same diagnostic.

The current replay passed 5,292 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. The controls change both a true and a false comparison outcome.

Previous fingerprint `f5ff7ab41fea6cf340ec1d788feda273de335c2c99c7074cf804ee75bdb731b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846f99562a316f66408d71f49845d82cded914703c44cf0464ae7a71500be52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2fe116461803cb104f220232a41c03debc650283f903d37e9a33543b057929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47096f645201b4dfa041b5957254afaa145d25e3359f7eb6fc117a7df24419c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8970201a464239043b588f682590f73067063feffaaa105b024527ac13ded4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5c97ad52f19768269580f79df6bd6c258cd096111fbd16f45ee539a2846812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85478c0d22922d23c3e07259ad0e34c7839ead6e6cb354775195f7b16c70bcbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cfe07ec5e767ce9b224159be3cdd271c84a323cb17a622751ab924d41cadd13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08b93d793efd7ddd06bfcac435bad1fec0f68e63fbb261e26f9bf73180b78e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c537cb774bc9a8ef1903d096ee715fbd02f9880a3ab1231026a8e46cfbe0d35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d5fca70594e769046960491c1b9fcb5876793c14f6af9849879eaefddaa754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e1a0e40c2af7e77a133177d55058cc465be265953bd680feef5dc3e68c4697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ddf861de8e2f8c93c34636a44b4e3dec5246c2ebf4674231d645251ff078d52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a7790da0b2d87c79997ef356893183dd8024e0f07f48e37e5022de3e01950a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3210e6623ab8bb7b1225a12c4633d4b19f93d9935cd8453be2f754e770c8c64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9dc39a5d4e2d569ccd36d9a0ebb1822618f75b006d2be2a4e38ffec283feb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5f8388ff683ea13c7760bb271dceac2e5d961fdab89c5e97ea7d4c5ce1e6a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869b046c9cbc8753f40bfca662485d076cdfb3e25f54277dc3e9ab1ceff1f06d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b042f74f6aafd9f8f203c7d337c67d77d82e2c6734905e6c7655de8c2644f3be`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
