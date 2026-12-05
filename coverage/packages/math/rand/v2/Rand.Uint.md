# Independent review of `math/rand/v2.Rand.Uint`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `a36bd4d76b1f0a2106461b9f6e6473339adf44d7280da46738cf14c45f971ba1`

## Independent review, 2026-11-28

Go converts the source word to native uint. Lean proves reduction to native width and the overlay checks the exact native result and one pull. Incorrect uint16 truncation fails 49 controls on darwin/arm64. The comparison covers 1,536 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `193ae111f3961f800bab0d521b2abd74f414edf57a495c7323b67de83feae77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae4fac3c7297862a9b4b145b4efcbab28f3edd70c15eeb61ea611a62948159f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f2f8b3d2262cf10236df5ab7f9db764f20612c285fe9fe7957d5dfc6ceb165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f35e8d4f1614b63c07cd9ff546df021e82bc85b0eb2943f8114bf0c2bb91d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443eda06bb4b9683aed102b0db4af852af898bdb45df964778fb92a5b3583010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cc15c4ef05233121f99c614bdd659e7d2d5cafc2a5f615acf19953f5117b44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23d31ad8e6cf07796b9456cd2f2124ba5d0c1c17fb6a3db45c01ec668dea8c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d766454c20f81bee774a1348510a03354e5a8baede34e26e282c78de136a6e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7067c12a75e64c3415e18a70c708f555733ac4c159e236119970fa54f6616669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9295da875b87c8c27d2ecdb42e823fc5bb14bbd2d4574cde206f75a3fd690092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `246ee9292a5f83569a1a5259de5df4c1d3e148b1209e62ce326401b34a655857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43f7e63e90cc17f1d62ca8d37db7140dd284f1e98b4b36dbff40e48d24e5a1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0fb6de1e126fa3ee006daa2cb9c0a46065c152bb96fbd6d181fa92ce4f11a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0a7d6497888df706af678e2670c9477d4187c92c901980375a1a2fabce2dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed735db66ac47cda6e174b3ce67ef0d2933ab1611200de4a61e2ad3b0fc2f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3205182fab4a2c17006211d9f3dac032aabebffbecc45d80bb2d7f35bba4b5a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed1e0e3cbb43c373270012accd7812c811e7ff43023e8f4435fe1a7fda7e3c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2b4c6ef4a4ac46635d7ffcdbc0017fb11f6b8ca954a692b3a1e0a609715d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64fca2f74799958307f67b25815cded06ab1f4261b7945878d68d757a7128656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07bad3d4abf66141ec2f0c1185a3730adbf9a741d029ca9a379d5b53a1120f11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52686d4d758bb59db4176855dae416824a2e0ce32ac20b15a7d1b15aa316d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d976b8c8738d91d61d279d08ebf542421d8786eaec073c56af4a6879e9023b10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b9afabae96430937efdc385b7e658166d6fd6e293890e5b16eded3a41613c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `739871407d64641fbc9fabb19b1b387e323930daeb72b0af0a5930ff722e6cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4390a53a62fc5a3aa8d8164fc41ecd4cd18400acb9a96e3bc199ee18c6ad21ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908f3a0eac85d866d372e627ee6cec79234625b226159ec3ccd1fd7d9ee4bc9e`.

One draw takes the low native uint width. The native replay used a 64-bit uint. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
