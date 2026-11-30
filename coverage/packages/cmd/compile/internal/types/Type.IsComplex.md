# Independent review of `cmd/compile/internal/types.Type.IsComplex`

**Verdict: FAITHFUL**

Evidence SHA-256: `d7eb5465f44ce07e185b33d68a777a19217c6566efa62b2e8fb8807e7ee90fa9`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `a2e0608d96e099abc1529ce3bd213b6def395c34a7f8a7ed9383e89d1a92acc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a02cadc6f76a55e491f23242bf8d6f72818a0508f1b82331b662a4e08e81b5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fc3f0b1a8bd661143931062f7cc74255454023e63891961f207d24b2901adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4435517534230a7681831b44c0dae8a6e4786886e5ce5f87fbd90db527616edc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98906ea0abb83f2846d1fdf161b21328be45c4f4425602070ae0d50bcb7273ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f575e1804d80689ff1d6de3d40ef7741c0f5a5a7ae6481aa68de4d808f89cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b7562ac5481cfbdb00e84387249f027f247eee546c97d65ac7e14110eafa4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d919af3b57f87bb10548216e09204b343d4ef0c8cad9028e5f6c316691aadeaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4d69a3317ac1d16ca69b48cd30469bd3d12c3cbc80f707d81a6c58c69ef3d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3a0af39bc84f62fcf0365ebb144e53d51336ae2e2599fd9c8b3c6b332a80ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f92be9cfafb5974281d9c547bd19dd0e9967ad80a5760bed20dd2bdac1d212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29cdac9b717e9dc6ef2c17f95529d98ddcbffc4ad85f3354e31820fd28ac509b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `664f4d895cd18777b9655d0418f17e1d3a5e0ec1f5e7462a630e352f34e67828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d1b56b55d63ec6bb304ab71c10822ff9ac0356e87c9898f62d8a9cbfaf82c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13714bb4ed0b7a9ecdb4fa75540f0ff2c8929f889604ab945eaaafb80b6dadd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6557d988b7cddb5cab9df6b9cacf197eed7fb216d27499aff17037597e5c1d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f3d9a50353fa9dccf4ae6aa47c65782f598072289f7b98bd3d35b3b9f968aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed611f6c5905acee06160be096ed00e846f7447707de1b52c82f052d7b98fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be94d46728718c2fd8279abdfdc1bd0e132f454d32bf045ca3a1a4dbb063493d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183cb6295a7d9272a21505bf119da78cf03d032688707a963d9ebd679e2ead1d`.

The untyped complex singleton qualifies, distinct from an ordinary TIDEAL representative and all other untyped identities.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
