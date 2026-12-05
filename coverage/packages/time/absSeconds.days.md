# Independent review of `time.absSeconds.days`

**Verdict: FAITHFUL**

The source divides the unsigned absolute seconds by 86,400. The kernel theorem and controls check the day transition at 86,399 and 86,400 and the top uint64 value.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `8c0fd36cb3d328a915361f5285c270f6ba3b682260df348244e7153662791d97`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ed65fdceb7591aa1f2d5ce95878a648c2b74ca7ceeab39845ac277bfc14918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7038f44727681614a56ab11425f33415b803161e8e5eaf1d8893d9391e0a96e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9a5bcf6d840eb4b337bea3c7e386cecb22114f28b4529de46e672c89d6be31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab22b76872d17fd435ae931e288e72c697dca5a1d7d180c53e395329ca6a148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cdf778b43259fdb6699e76b4d2e39fba318bebe100de9e25416a6fc7d3c4c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54425978a86963e8f1ecf0c312936da7f084dea449f88c4f65eb9350a4935ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db9e10fd19e7732d36dd83b41cf1030c307c58256807fb45aafdcc2cee97dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00c8f82f73f7af3881e467e22b4e564c298a7ef86d1625aaa1c06532a20f596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edae52fcf8d003f949c94ff00299895018337060f3e383d615099a5cf3da8799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcd8e47f2f864237d9d3566e3ab34ff422f054d5ecf89d18aef069e7dea53efc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38765b4f5cdf79503f5ba070e84c2c562d82d0bb77f3d00aae29f24896a81b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9e9a7a3e4fdc219548c3adc8eccf361dde3f4b9a029823ef147d3b2a749172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c364682bacc1f51cb5f724eb1bdf08f4e79fb13e2eaa49bf443a9a3c6182537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a0f189cfa40f9a88f20ee2cd547bac4ea16862a8b4f6455f2c743f03b037590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `420e14c44d56a2fff261424307613882e4ecad4da04315557fffa4c415486ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5081d4538ac84ce60c639cfa9c7077345906a82799810706599fdefc1553b90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71e4d92f6880e3f9e689592cd1fc05bc354e1262cd68c490d362f59a4e148747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1aaeca6eda3fc90c041496906ba94c71d9469679d2fd43f1ce11ffc95ca7d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d09b344a37f0049bc7f256561e7b919354e4b140b9bec892c2e20472d3e3dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c3799e126515247983bb4265813787c0414154112a0e8cfa367250c9934217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50e0fdea3bd6fdc79fddcab8d972d2fe2579d619fccfe739556474fd96cec84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca0d688bc7851285665fcf031bc0dddc4fce886477bfb5d067eca0b975c7544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c27ea18a21bc4c44d7ed3e7d6bb21b9b19d9d679d48b0b0cc3d25fde40a2a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9889d1c3b7e32b3f7f75c0161aae1f7ae24d42141f5c13e50336ff0713c1e1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ea0bd14a5793a5374cea4f0c52ccfa504bdf8d878e56e34669801bcfb5ec979`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Unsigned absolute seconds are divided by 86,400 without first narrowing to a signed word. Literal controls distinguish the day boundary at 86,400 and include the maximum unsigned word. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b070cfed0ce98e0d50d6c26ec8ad195d20ba64bd50af8b4f57cf0eb20f0c27e8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
