# Independent review of `time.parseGMT`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. The three-byte prefix retains an accepted signed zero and excludes a magnitude of 24. Short direct input triggers the pinned bounds panic. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `7b7ac85e1a4baa2bfb06d64d1a5547a62d1e6eded54e47a7d77bc8bfe98e9abe`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3ff11d69f81d82e8f6398ba99920cdaa8464e34a4fbc7dae1f86a435e041bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961e663dafbb7c14a230ee843e688ee39a36788e7091052ba11c93a6862dcfdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96da987739bfe4dbc8a8067f859bcec0ea534a87a4f864a0303a38e34f6cf907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `243e33b010505816d6855e714393e01ab419e45ee21fb8b647ad1ac6ea254792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ce419de3cad797e0f35be858fd5feee1bc51691a2eacc5464853653cb2d2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f12324e01fb27f5e32b90c8f04f7a4baba2eecb107714edd15b9b1356ca841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697fc92a24d403fb6b4126c1081bdd41dc3715c4fc44dfc5d5789991d7e9e292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f29c255c999cbdaff420b4f46e6e3621ed69b83f469484c49d37b51b819f2b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab936d7b719cf586ba412474a80ae49fbf95c4dc60e57f74bde5f7518c4db5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd6ba596faab833822391547ddef141ca9f08deabcf99231e3eae6bb92a2ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `441c9f4fe51883173520b38f016bd7b752b4624581a1f907627d0cec615f6adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e363096f947bda5e0336f17c1bf8f1b35b955221d53d1f579758c2b86dbae3b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf88ecad5cff67987beeedde71a0123c0bd74fd45907af52bcf0ca45c21f0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4d0a2abb686734ed01029b5668f408707aab9661022510cccd3d71d841da17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edca71e060b23fbc730f9a39394b81eda9868be282cfa9a6aff23f2760b6c91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b2b5cfa6530e439a8dd196ebf14b0b9f8fab0c6cc55edab2fcddfd94616ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e19bfa6c2e582bfc004fab281412214393f1edd6dd944ee9143e1cad79b46c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525fcdb50a81b1380d57f9ff12060c18ae70d37403937b3d3ecd22f428efd55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7927e8c4bbe9d2fcfd191a2ce99d8dba88899f803687d1bbde7a5218f01cbf4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb2b7d307a2b7542019e9dd76e977b80a94e0529d7bf3e91506963031bfac64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89b88325018534d4cf10c1d6f94e8465f0d231335cb54a948e8b3c24c1d1a70`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper slices off exactly three bytes before trying a signed offset. The controls distinguish the short-input panic, exact GMT length and optional signed suffix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e3698190f856c6426d8953a2f54344d2de591921cefe76544b9d16668209ccb2`.
