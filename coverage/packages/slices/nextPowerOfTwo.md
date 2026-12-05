# Independent review of `slices.nextPowerOfTwo`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/SortPrimitives.lean) · [Comparison](../../../difftest/slices/sort-primitives/check.go)

Evidence SHA-256: `c91a07ddf7680fcef8548e1c5a9229e8410cbe9c8d070e1c3c2d63ad57a3aa63`

## Independent review, 2026-11-28

The native unsigned reinterpretation determines the significant-bit count. At input 32 the strict next power is 64, which rejects an inclusive-power implementation. The native replay uses a 64-bit word. The shared driver checks 35,526 boundary rows and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `26d1cb957123810c19e400a7e9d5c3567e335f5ccfc04c8e3ce82e6159ab7216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `844221f62a74348488f7adb9eec317d8515ff2d42259bc4dcff262ccc28f064c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c48ffbcca2f796309f4b0225298e799c6eb6bf5525ef7e0088ef6b1da3081c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c2ce2e6c6e8fff3dd4f0ac695cf948d395b945e80f3713bd3e1d6e8519f36a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd7227ae463bd659db21d513ce6b68c06932401b75df49586362bcf60007b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8605c230d2b7fdd01d3ccfade3c502bd8f1373a650e937dcec547c56b028241f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7cea25b66e2313d0c1dd730df3a90fbbc682f4010dd755073571f435c53a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564202291d244cb262f8772b623335ea4d428579de85043a7ef627f8a5c22153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b631369ea0fbd996416b4bd408d9f740c1cb542b10a6488233f771d45cfa9ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f1ff89375bc6a78efcbad23fb94dc69136b24cf5f576caeda47232b9040a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc43c9d7da0f7b8efa1c97a668454803c8557c0661f32d47dc578342f306b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38cc7158cae0dbbfef8631d5c1f658be78514bd71605bb777efb83672dd094b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08459ccaefddc4b0dfd2ed31f7dfded93632c6ca3cb0c90fbd9c3dc72f0e0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82037fbce11287195c4470b0858d51c419a29a699a4f4d0e6a9abe67ded4ffc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ceb92428c094ce82e6c318f62ed4eff9c2f9b589e2e577106c4738bb50e10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a49950375425d5a20a8e60b12077f938f1aef9ec60c7301c526ce0807379c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ca26df8d8584b1cb7487860f3eacaafe02361aa9bb5b7f99531ffebe0d2731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22aeb49f2b318820f4bd129cfb1e60c95bb105169577520d8cee911f2a79b452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c0451a9145f3a4443b8026f7cb16896b8281f9e5f841a89c237ce77bc5ef2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef07ebd4c40b03bd11e83685d595a4c5b8af686bf49a7b5a7e376383dfe03fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba54236219a6776c4391b5ef3a925b95a09346c2914f6331bd8c3b48b1aa906b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164d5c8c68f633788c88bb61336b25d376647893b5f4a5b2ec08d4118870b57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf3cd350ca72cee16e91faa6feff16d3fa470b206d4e11b87fec0d5cf61d20ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186eeccaae2ae1eec45985f44fb443373e33e9dc99b389b207831e5c5fa1ef15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae40bc0e801b1abf65a410a6c8de8b4273559440fcf14a20a40b30be09a04c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcd722b8228c52a56af55d63476afa36ceeb1383df73e3edd4544df9e36c8d7f`.

I checked evidence commit `f15e6f3` against pinned Go 1.27.0. Go converts the signed input to native `uint` before computing its significant-bit count and uses a native-width unsigned result. Lean applies the same fixed-width reinterpretation and shift. A shift equal to the result width produces zero. Zero has bit length zero, and an exact positive power of two doubles if it fits.

I ran `go run ./difftest/slices/sort-primitives` on darwin/arm64 and replayed 35,526 boundaries and 20,000 per seed 17, 2718, and 65537 against pinned private Go and compiled Lean. Eight literal fixtures passed both through `go run ./difftest/slices/sort-primitives/review`. An inclusive round-up mutation gives 32 on input 32, where native Go and Lean both return 64. The control also checks zero, minus one and native MaxInt. This replay exercised native 64-bit Go. The Lean theorem includes a 32-bit boundary, while native 32-bit execution is unverified here. [Independent control](../../../difftest/slices/sort-primitives/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
