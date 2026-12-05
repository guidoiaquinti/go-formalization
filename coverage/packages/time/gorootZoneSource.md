# Independent review of `time.gorootZoneSource`

**Verdict: FAITHFUL**

Reviewed author commit `b6f7aa5` against pinned Go 1.27.0. The desktop source returns no source for an empty root. The literal controls preserve a doubled separator and the exact raw bytes of the supplied root before appending the suffix. Both scoped Lean theorems passed the axiom audit.

Pinned Go and compiled Lean agree on 1,028 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject seven incorrect desktop observations. Evidence concerns in-memory strings. The zone source suffix claim uses the non-iOS and non-Android variant.

Run the [reviewer control](../../../difftest/time/zone-source/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-source/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneSource.lean) · [Comparison](../../../difftest/time/zone-source/check.go)

Evidence SHA-256: `a4c9a8fbc7aba5abfa43e1b8530f54e1ba4a6dd1c0bbd5ffc4ec55dc92227ee2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c1f170c816c26d005aaec254c48a109e66f7c0881d7dfda96758d918cbdc24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09aa9495656656dc72dc31f59bb42cef7937c27bdc0ba9b10156195848849eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a6bf6569abaf64d266db77e65f5409db120fc1012b885fabe873dd2a64eb76c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7f0eda834b8f53d15f4befa8813ff99bd63521c6cedbebaae30d8ef91e148a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2200927c2e7134cf18901f5250fbea8b96a8015202486d3b3b7cd4788224ce58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36871fd90d533c89f61f12be2d8ee925bb2e3249d09c38c648bd85934ed8148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81ffba1069563498c8d6341a4166c769a23cb964c6085dc09d4b0a0a29044f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e196a0df3e87987115c80f6cb8afa2ae42b0c1dc8d8b684c4c1affb3a05a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d8b2ca2b0c6267c66db6bfda3a70d1a05908e93aa9451f24cf878580411620f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44cfa86a2bcdf3e0d0c360a03cc10df0038020e71bb395e4b6fba37170dda56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d7e41a885fa0b29440ee09e3be7b8fe4ad739b68bfec073af0c8c19748dcc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192d87f7c91d63a4f249a802c4df1fb73a0ccc4d5c0abcc3e796666935133a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d77032cebe8a139f098ec208fdf5c8d2ed4e645861adf742e126a3df79e6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ebf80d837e9c5f0d2117f9085e4b75e9d2a659e3cd969bb08f5c56317c8f05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43addc79e0f8d035da49f87ac7f739cbda536245ce0063687371486619d709e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The native desktop variant returns no source for an empty root and concatenates the exact zoneinfo archive suffix otherwise. The independent control distinguishes an empty root and verbatim byte concatenation. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,028 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5a51e87399b304b1c204ba37c5a9ed2af4193d49f010d8173c1a9bf57bb00bf6`.
