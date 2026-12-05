# Independent review of `go/constant.intVal.String`

**Verdict: FAITHFUL**

The source delegates to big.Int.String, which renders canonical decimal digits and returns the literal <nil> for a nil pointer. Native controls include positive and negative multiword magnitudes, zero, and a nil representation.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `4fa6c8867a775f5fb19124d7dc74fc1718c9cbc19f418fa94d9c2fcdbb30545e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `e6bae7a1252b62345d1169bb98673e3499af9ebd775e101e75352d8bcbe9324e`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f7355e1e39e549d8df3b382bad0bc5e4fb9063c0e43c80ad51f506141dc2c679`.

The method delegates to big.Int.String, including the pinned nil-pointer spelling. The Lean model represents nil separately from every mathematical integer.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Formatting nil as zero failed a fixed fixture.

Previous fingerprint `cae300f826749a665c0e074af54377aa0cd929cc2a44e924fbf029037e550b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c357c219b3f89dafbcb6a1e350345ab942a03a628dccf4e1188de4d1a85c5ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9350c675cd0d7e00e23ffaa9f9d6ce418ffb6c3189c3f6ecf3e4efaf8fa544e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0528fc3b92e5ccf2491acd562f354e7ae4b90906da42f215496c9f2b9e7edc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fadba23d8c76c0ec0284719c0c7b140ff772e67364f78c34e33da66728bcac7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac9d8f4ca92d478e769b2b193b32bca0dbe5605148fba4c1f9107e6deec4e56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b884a55e791e3581100c2c4a9670fbdc6681cff4fbfe009cc7285599a071cc2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db43b6e025da1c752dde61fd2aed5342b092d2bd00588356e43369c7c1e5b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2061e24db99aaae2fdd329d906d3d21deb14b9c65a38cdfd21e740e756a2f384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61428836bd3c4a440f51b7cf5d731ef4d19445e27d349235d699e4cd654da5f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f1aa9fd1a7010e75c1ebf0ed1cef1c257b6edee68c8782e2ca760c6b8e7d705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2779ba58daf6b641d06570a403e23607e5ee4558f92836b84aa2326846a3e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99d010d9ae0b3ab247991856901119ec6012c8413151cbe4ebf823bd144a466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef4970c8722fa98f732fc95bcef4976d645af36b2a7e879e77ac365bc28303d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f2ff4204cccbd3843146455c2ec608aeeea25e7abded26dd785198cacb3815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a89795f6ac1b257c25b714b7df2e8fa83f5155f7429baa78a30274fa8ab9d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e45c998dfa690766af745280f875bb2ef7a34cacc1d6e1e17d9237aba3555c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626c4dd7e747b3506cdbe7a2c341274dbf17c357e9163783b4d69dfc699d1bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbb63b376f62b12abad54cbfae0efb122ae683c8bad2afdfd21fafaef9a5b413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09494c2e7fa9251eee5d590fe19437e006f5f962ef442f502f968ca58d634444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269d51f48d577bb72d548774381db016e258004e851b2d3153399f2b140a6ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af6c60e7f94dff56f61a59175ebaf6dba5721e314ce5daaff82380ef0256c754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0481398540601d79e3bc62cda392a34345d1f72d176bb8a471a7d4a09d1826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38709d8ebd0fabfca8efbfc08e398383c1974178eea0c6b3ac65b951055d7c52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d57842ad1304476ebd8eafd60063adb80cff57a964f7a1439003fdfeec987ed`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
