# Independent review of `time.Duration.Milliseconds`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `68d72a70286d16d942670adfd39f192cf5117baab057724c9aa7ed1c0733931f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0367fe581ba30ce95f4ed56add2c37efc4520360084c0e6e241bd7862f2441ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcad17fd9a9c54fd9d3ddc7da9fdc28fe51f250e6930dfeadef24f5867b0718d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0f13e60f7bb4dbd1599652fe8cfe4e059ac48147a4a80afbcfadaf968ff638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b356243f7e3f9541c2eceb6d0952c7bdbe9c901a967e4290c3bc8b5a66c491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96af5aec7a01d0813c288784e7a3b12ef98a274e4e2052373e40ac60a3e387ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d6cf18a37b6247efe92569cfa4b8123425aa057e49dced333b7db804e10e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83792f02fedad87a1366addd806b0b95de34f1e9abda7ba6ed65a3fb155f2f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ecb8a5eabcdbd3cd9ff4cad98fe22436ca58cce95e86341cd15fc7874c6624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7beaf464c6b06c8416e229d4fb4a75aacb6f6e3204b3852d7885c01f1692edf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a02299cdfd3f58023b44caaf82dc3a2b7a323af975ccb280b850ded43428305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6dd355d3f083c7f356f589c49ca53254ebf9e583202a1ddd32106ee6c8289e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b966e38d143ad87ee13f6fb612c29bdaf59b238ebab088ed2831f709e1782cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612d67b3421fef4edfa1e7c32b6abbd73a25872b4b076a03409c81845b04f9a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27de376a7e1e8908c5e055f1352faa09a223d667411c5366b2238d15155acf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdd438df3da44adce20f342360528008e96d22cd2e1a36f0eb5192bf2b7372c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be0a61eac03e816b2b8ad9ac14bbdffd8abac61f1d1acfb32d2a71f0a52e61ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc02ea51b4c3cfd75b78f481189f95c1ade611c594f5c560ac1b6fb26d32fc0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eddce560b904f8443ea2eb0465a897c5f7d7ad9feb482dbbd2281a239db611e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9787bd9eb950e4324e1a6aa8809c118cd4f826cc9c241df4a065aa59e40ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b556bd1ae0c6175bdd3a15c9e216eb70fd045dbc8ecd231eb878beae6dee7f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d2f983a0440d18638407cbeeb191f93318972f33194d20addf68574ce93005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66edbe3c2d9510b13a9d52486fb33430b424bfef8ebcfdeebe7108e82f856cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a57045981381a2ca9235e13ce7a1cb54f59ca7d9e350c5dec1134e25ea4aa31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7367c6f4248b4f1e1ef58a1d723a063bea6e9e5955bb507402aef388797995f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524dc07d562863547a1189505b038ebbc5ef3ad4058038ceb530440b6c048837`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The source divides by 1,000,000 with signed truncation toward zero. The registered theorem establishes the negative boundary at -999,999, and the independent control distinguishes it from floor division.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Division by 1,000,000 truncates toward zero. The independent fixture checks that minus 999,999 nanoseconds returns zero, rejecting floor division. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8c7f30bd12a3586e02309aef2edbaa64e746cc80beebd8ce3c0380d38aed858e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
