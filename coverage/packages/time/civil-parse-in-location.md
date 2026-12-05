# Independent review of `time.ParseInLocation`

**Verdict: FAITHFUL**

Without an explicit zone, ParseInLocation uses the supplied location. It also matches explicit TST and numeric offsets against that location. Using the UTC-default wrapper changes six results.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 1,164 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for the three registered theorem pairs. The reviewer control passed eighteen independently derived literal observations against pinned native and Lean with exact stored time words, location class and offset. Invalid cases returned zero and the native error was a ParseError. A temporary faulty dispatch build failed as described above and the restored driver passed again.

The six registered layouts are DateOnly, TimeOnly, DateTime, padded 12-hour time with meridiem, and DateTime with named or canonical numeric zone. Literal cases include century leap days, leap second rejection, comma fraction truncation, midnight/noon handling, UTC/TST/ABC identity, matching and unmatched negative offsets, negative zero offset and trailing-input rejection. Scope is limited to the stated spacing, fields and fixed zone fixtures. Error text, arbitrary layouts, RFC3339 dispatch and full location databases are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/civil-parse/review
```
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CivilParse.lean) · [Comparison](../../../difftest/time/civil-parse/check.go)

Evidence SHA-256: `572a56a8d3dca1c95e8be317049061a69755750f06c63d630ae1953952822f3b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a841cde1e53df3098d6ce83289d7655e48fd331302645d10fa7ffe02eba4927e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de63f4ecd8b83be14df29fa9cb7b33dfa15ad2ad38d890315989076a3cb15c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d952d6a7ffeb0f5f9188556859dca061592693fcbd7d77df6c1bd63d1b0aa6be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044bec5940d50ce9ffd6cb54a4b8bb75699ae424d1f4d6b29cf528186a92e863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9eb66836a4d28ea4c1156b7b0ff4fd3adc79dec623996191562328328f5fbdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63dcce06424b6f52010f38535f5f52e89e7250605b47a2d4e26a095d71aedc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573d43258e32829fdcefc2f428899793769020e9cddb0bec355a0dd285a3bfd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1beb881e226b580d99a034a12ed17642c1d7d59ec156b86f27902eee5610e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1221e84895641191e7a61772c51e56731e5155eafc4d04287c360fa7cc8008c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aae2cf9bd5a6e1f6b62e499e3f0c8e84af04c2bd409cb0205bc1a753794facf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `922c2cb2ce4f78d2e7d32c734d92b12b0ff0a560e021437c35b5a7461c023a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c4a6c5326fded1e0e4a2378c1d588df9c499a56585ec5e770c3274e3ffe5dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c3266682d5687d4dda2daa2e536104b768560129eea19f97eba4b425a63d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b44a371c6296c0a2adb1409a202bb99dcc3285161c45be45b301a0c7ef274da`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The registered layout branches use the supplied location for absent and matching explicit zones. A temporary UTC-default wrapper failed on the two valid date-only fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,164 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6dd245ccea502b14d7a4ce18489a2cda5d3463f71d3349450f38d0d1237cfe3a`.
