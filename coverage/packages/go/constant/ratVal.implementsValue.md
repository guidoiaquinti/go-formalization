# Independent review of `go/constant.ratVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The literal control preserves a reduced signed fraction. The interface-dispatch control independently preserves -7/3.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `c92d298c1bd68f1552d4d16fd22564ac578fa1edc140d6f6e4ecbf969764c0ae`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `49903ed4234d959d59e0c5c9adbaf527a2a7f586501d70191bf0a381270614ec`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `73c7553b30e32e43de44e999648a918203f625e60051d6a7250b2d9d32ed9907`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `058d58573a72ee134580733e24a0ab282fcc35b24f2f18738ed925cbadc6a2c9`.

The marker does not touch the rational payload. The overlay compares canonical numerator and denominator before and after direct invocation.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A changed denominator was rejected.

Previous fingerprint `f3430688b143c1c795058c4166a47a88a560f6c57f4df10a998e0b10b11dde31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaa378ce13fe8bb169e1d9584f8684a0248c5de8124022ec8677f4af9a9d9fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad931de799233894683acd98b4ee153bbaeabaf13ea8acf75825c7d7b7aecf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52fa3e6834a710144c56de676fe6ca46be999157f153b098cf09e211383d3f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb76a81ace00adae8efbec5f7354adc50c6105fe136e2bf730853c65298b1875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfd3049452dee255bd1f3fabc222037b49347c95cd7f2c4547518e10a1119674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cbf7d6c3d4001bc225d6739f2a36b986ca5855d398c18339704edb63f98b9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2e198ad2b03e3e09bb55af44e22758fbd21a00fab99d9dca2cdb290922ccaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a35aadcbf0f53ccfd1890d43c0722b6b6fbc0fe9fbbb9f864a0ddc73eb2b3af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8057a72abd49e93560500ce8f0db376fabbb24f314f90973ff5e3876b99ce7bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847f52eb32616a7a2a3e41ddd473fa46c52f91bba1c2df2796f7cad2ae1210d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc1044cedaea96b6e031bde05b920befc6bd9a472dc258554ded09e702c755e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47268d231db23b8bcc771d79e05562d32280168754806f4ff884880f2677b42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02381c644495adf0dd07ada383ebaf8f8d132478be932b1523637231556a7721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4daf0b85c53b2ef83af5a10e406b6e6e69a0376e2a71c427ba8169ce7967e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff81983ec3ae381e82b33e8b9a6c5995ca6b9135681505e297f4db510a543e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612bb83fe6ad17ee56bf0480ae921542f6dc6d1e4134cec040ec1527ae1134da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232f6fd3382fb0f5d611a4a24a54f8a964b190fe17dcd84968b355ee51b03df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67a39b5ba0768a8967c533d93b4a7d84c574f54e43e3f10fc9a67247d2667ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac078a5cf036fc9aecf9f66a6e51f76871e19c4ca7aeb83a97dee96b30f66ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bb8b36d269356fddb6a3a76adbb7624c70bdc23f90603dec20d45011d9d1561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd96d0bebd5d971ea03db0ac077b136129145622ee23a2a50f536cd90d33b210`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
