# Independent review of `math/rand/v2.PCG.AppendBinary`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `1560f0b0e4ecb587006b08e2b8e25744559aa5bcae4930b61cdec5d0d5eb2fd1`

## Independent review, 2026-11-28

Go appends the four-byte magic and the big-endian high and low words in three stages. Lean preserves the output prefix and serialized payload and represents partial writes to the original backing before growth. The native replay checks returned bytes, backing reuse and original bytes at 8,450 boundaries and 60,000 samples. Discarding writes made before growth fails four of seven controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `ef8c0180a2f5aba757ae7064eb7729a96cb4239bb43bc9a26dffced6a40ded6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d288dafe727379ba291d63ca3a58387d2cdad807dac9f36898b4d6cc58faeda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4f714f2a92f30ef809bdf2dfa6ed57be60c8439a7edfec218ed93fa016e8c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac30868d32aa2c2c61ceabf5dee959e084f5ffbd7748c69b14c6a291df9c6010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358c08f0e466e3bddc92b0a3f07bd51d89eb335b798b194bbb890d2557d65fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dcc1f5d623d48623113540ec0e8d972030491bacefc2c06ea3ddbd0bfd07b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe9ce3df4f6f5468b7a2bd381bb60ab6d756391ad735f94bf2d9d8306ddf8595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077ccafd0dfa0b4d5787944355f3a77dcd42316d6339d84c6dedcb6ebeb9feaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb63b18e586550ba6ef9bc9e35fd443f06428529a54494c3ae8a32a1267c1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db88158f21f580d6b25849eebf6f5e108d8fd1bb7cb159c4d04bd09b3c52505a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bfe047085b212ff6221f219c096cbcbce94fc9fb4330fc7fd96337df7eee9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de91c87de43d5b25a032c5c8606651b3cde3913bd4a4f921a351d447d5ff196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f376ec908d51ba4ae6fecc00ca68bf185096f5b3c3adeb78d5ebb8777433ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56027611d24608428f1feecaf21501ce22d5a548c713643a5f67e1ad833d4ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a790335d1b0905cfa0690cd89ff56cd9597a1c7ebb2f024d907d418724f883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a598d0bbfda2cbae7e9fd8de3ed168e5e32a574a43926ff2709e1d4eaf85ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5908f03609a3099f108d78d70d2328d4ae281b077fcd0e7a13e6c9afb0ef9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0538e5ef2ba0366ec752ce703b0bb036762162329c7c6800448e5fac5676b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71e9c5dbca4f232511cabbab880390728eebed6f88c8f662f78c3bf75076aed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e2b612ebeef7ecefef145db3cfe7230dc607a3e10650d4a99feb140581494c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e7fd4be1fe0a1521b790033909ee97067ab29b110b84fd4bb35b18392fc1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4532a2a962502ebb01f780eee4d7e42573d2cc58d68e0286b31980e5ca9e8fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79fb3cf4459d6ad92f72fbddcd20e4179e303d1e85657db12d1887321966d22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1d09245faeb53dcca41a050858d2b451052f9b7b030e438d2f12574bd4da20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e77374cef509093c8776e366f27fcdd9edf00de86581d2e2980a02dbf1e5fa36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4828912116f31730268a8d2b71ffe9e5330e2f8b0bcb4f848bccfb8886f77306`.

Appends the header and two complete word writes. A complete chunk written before reallocating remains in the original backing. Fixed comparisons bracket spare capacities 4, 12 and 20. Omitting the writes made before growth fails four. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
