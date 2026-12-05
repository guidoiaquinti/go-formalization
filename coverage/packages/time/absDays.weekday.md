# Independent review of `time.absDays.weekday`

**Verdict: FAITHFUL**

The source adds the Wednesday offset in uint64 before reducing modulo seven. The exact three input words that wrap are all in the reviewer controls. Reducing before adding changes those answers.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `4762fb62589c8c87762aba7e628faf17d6da341de10cb5519b194f246f412891`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82add03a5ebdd9e8b7a3181850e2b52b2bf11fb2ba8adbb7b4f17ae423efb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f1666aef05a7387eb648dd0a2e37c0f093c5520dcadb6febefd8afcc93e0f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967debe2238835da75c982cc9690524527f162a9107e0806835feab2e6228eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30fa42e12b53513535c88493209c42c7f182c05b9eee357ea61b113776e2325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbf06220be95436b0db4ac5c20c7a368913757d7156d1aa3d5ba872878981dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069d0005a8fc00a92c3ba953a506f8bd202d3864ae4e615bf899e8a4b0706ecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ac57880c35dbdc71da31f75b4de4f21323ca49ba3f9b18eae9e923a3fe5330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a943ff5733723c73524ee9b1a662e87871204b34f3d6ed83b35e91c39d4204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b5a24c0fff03115dc55f65d3f98c0e9b733275cee6252dd04df09449a014fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c06a030af240b60a2472da2f4a50295178f29ff561a66b593613c6e4cd7dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbf3379485b18c8dd75fdbad1e6fc883f46a89cdd69f9e48beb7023d88281c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00f8796e874dd01c5ef4f2410e3d85582271be13757040245d1ac0ecf9708f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337974c117751301c1162fc8cdbcf8c2d3dbf8640f68bbacfdaedb86c68e7bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ef220b2ea3014e9a96e59d2a6f5822915083eb055e1a597ed2c75e076151e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c27e4c94178cb4e1142948e2c18ef16137bd3e35d6820eb333775bcdc95fd0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5428803b0ffa40711169aaa29c83fc39836ba18c188c6a493b63a5ec4418b743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7fcc635d9ab0480bf5ddf0f64f4f834055c582be8a7d29ac43b36a608d8e316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2fed115dd47dd34eb42c1c838356888f2b3068d30df64bbbe32ec6f466859b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694d80f82c1ce26d96f6f7444d87e57b87baee4b559db7dd4f37aa9df3337913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0996321e9d8e5c26a4fc79b2733e9ca59aa964a5a5edfd550f560875462aba13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9536c77c6cfe24a5c6024d10513f987c412003be1ebecee714de6bfb2984a385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffc31059e8319d91b185fa17dc1ee75231452a0f617cc8c24e64b58046b48d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `437bef52fa6f036d235f535c880a8becd4d3e7713bedf1677d21975016a592a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b054804764b230634f0d01f0b845402cd859187f945ef6c78c70dc184a07fe7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57737579b2efab042e9b36052afac15a493c083fed86d3e6cb441d3929d41b9c`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model adds Wednesday in a 64-bit unsigned word before reducing modulo seven. Computing the modulus first disagreed with three controls near unsigned wrap. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `c59ac6754cee7573703eaa4ed6c298cfbc54c9284d34f9a20f00208dc6c3ff98`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
