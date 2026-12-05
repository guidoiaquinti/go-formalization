# Independent review of `go/constant.int64Val.ExactString`

**Verdict: FAITHFUL**

The source directly delegates to the signed value String method. The theorem fixes the equality and controls exercise both signed extrema and both width boundaries.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `5a8fa9541bb3f299c52053142ba595547070d2a0327e065da41220213ece9618`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7349a1802b4ce7b3f5849138663891f0d45cf3681bf84c28ec7f890c1f8c919c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `2b26bfe254691700e494cb1422cc7d02b33eb12e19aa87e36de93d01e081daf2`.

The exact method calls ordinary signed decimal formatting unchanged. The theorem states that identity for any signed word, and the Go harness calls both methods.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Narrowing the maximum int64 to 32 bits failed the fixture.

Previous fingerprint `609502d299e5e1e1181dde7b6f9ec4a83030f393cb464c67b2a772621b6f7a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aadcda52217f17ee7683aa233e220e5990f58390fbb2d1328f13471298c3ed06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565812900832d8e1c403c4a3d1dc1bf99a4aa5f31e2b45a4489faf36c29a5889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `113cb592be5e4283b4463ede10c81d0873aef7a1875c9c5d272d044fa0a69332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e15b4c17b353990b020af201aa32d8b3ac5488893f3c1db8f3c2f798fe64174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e017385c8d9fcfec905d0771cc9cd31eb18f5b2a7e651b0ac9e3375e72ee78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `690952c0bc825d48b9820fac80f2c3c83c13bfce68718cff325ff981e8a2e83f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d10e0bb4e77b3a847d691e0dad3c8bc8f05e960119d76632f745bea1e1259d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70deabdf0a5f6d0bd0087adce93dd4f545c8c25f9fabc7b9e151de2d99135ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c32e1ff2d397af668442decf60d2167e6fd78a59903d2a9ccd722ee190436870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761c760df30aa3573b9deb47a650e03e2bfaff0dcb038e459dee21f0374e729b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b25aca741cf31e903a3e25f49b1f2a723db425f2b9cd1d7c4d2fb3eb11da0b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fb27a9cec81f2cbad9bfad12ae2506f2e6e1b0ba8826664f1ba2eab68a8b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0cb06916938a6ab8cbee46e1f255f88d4204e01e1f06904cea8111f8fbd6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b75c876a3cfba8b659ce7a9a1dbd5b4de737f49d634aaf4fec33475bba228ea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92d365681feaa944822abccc0e1e9005ccc1074cd6886a210b704429b9624aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb78f960bd07ec1f29dcc62b0d4e02142c26e580ef4173d5854f625e9be7a5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b5eb1a7657874d591363e08af894ea9096df3211f8e4661f6799a9df995a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4a30ddd8ebc38ebb1304bb4cf595884129011dab28d8c858c1c4494a2e8044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76258895bab16d0b29ac649411e18e07a81420dd7416bb54aa8fbf07f9aa5616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0cf76b446696bd7855f46078e5270a52d9d893b4ba0607b55356e43789f39bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7417a2d0ef659d791f9e02a61be77eeb70aa2520fa41f5aabcd76059b802e52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cad256fcafef4a242a14a21ddd23de3d121b094ccecc481a13a9feed8dca3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c807e53c06e08d17bb82a4f63ac68068f55791bda3e94b1fa8793a27d6eb130d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f03480213c40f96e3e526085f0454517916d6db02c5839a892349c51284645`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
