# Independent review of `time.absSeconds.clock`

**Verdict: FAITHFUL**

The source reduces by 86,400 before decomposing into hours, minutes and seconds. The final second of a day and first second of the next day distinguish omitted day reduction. Seconds at minute and hour boundaries are also checked.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `a71cb9210f0192f095b2b8caee1538e3b09ecc11b635dfb96c92ea55e42e7944`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5f4c5d74f52f1542b785c57b6d189aa624b6057596018e440696550f13549f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d78efb0909db68ad77a32754cd2b45abdf2da6e6df3e22b1a972e12a2bd4c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2329570950d26a10f92a730918bb1ac8e5e078aacfb2a626473f4d352651deff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4b31245aae683a1c8ad721913e257a156aa080b1f0dcdb1f6b5b457e2a35bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f66f02fe3d5fa5842d81f144d81c8833537f6c855e0ba591284bc789e4a8ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b104a351bf6e9715cb90df97cb25fd4ce65a3bed1e2a0f301b0660d5d46bd28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c18aaae5cb741d85787f7fbdc19d603d657ce889bd8314c09dbcb5775cece14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8508ee6365443f2ae0a51a4d250060c7b4854258f2e6a22222d4153feb852a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7cdec801ee8f22694f4bf1a7fb40efb6ab2cf521c795fe18860e0c39367f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9ae01b348a2b157eb93906a9175de3a77294f07c426879354953d8f6d4e93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3644cf8c1088ed457e4f30dc86613d0370db62968ba28cad038c43b4d4b2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d5ffc667715906bcb07f83153369cc896fedadd0f86a0cb713e0a7de0b7fa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2591ff337b061c228f6d6059f9549cc928085bed228967519d5651911352800e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `425200b842bcd13e61d76c1976fa92536206ac49e209b0193fdf02ce745cc944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696b4e5f9b23025e15fd8824075aa7b7183dd660a510b72d6321724453185017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffced36d1eefa4679b3d14eed800383dfc4a93145487eab8ff12cac95a443ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98ab2272571a79d071fb20c475156e344898f2fe375aefe23b638f22b99904a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b46db898c1e0bbb0fc3a00e65d068b5e5d893f5a0f2bb49becf4368630f6dfaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2f47896839c0d88008c32b46f8d5c3e5bb0019307838e9888c882894c16a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d607d2c5d5343b2a193a2087ad048872dcc2ac5bb695caa2816748e38e6b8fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e533f39da8ea83c85392bc0d211e74db6ea6babe9a4e5138f1b81e35ce38521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36a9dca082efba5a2d63f4d9507ba739a1c625a43c7ea172f98288380733fb3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c07e39f362bbeee0aee2f738b0a176e339f97737a1386e5558d18ea77079c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46164b1dc59e1fb3961fba93da11846361e38ee9e2b751ba103a74953af310ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57cb1a1b9b8bcad5c6b2a8c67bbabd3c12591c04c302dd4979f976fce675797e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reduces modulo a day before extracting hour, minute and second. The independent fixtures exercise exact minute, hour and midnight transitions. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `421d0f2f45de28928db6d9f8886ea79119e8bd3d376de30c9897c4914b7b4982`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
