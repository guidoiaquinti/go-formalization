# Independent review of `go/types.object.scopePos`

**Verdict: FAITHFUL**

Evidence SHA-256: `6c5a343d2855716a48e4545502ea70730abbbad58425b0997b25982ce8d1cf11`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `3ad0f16cbcd5b8b9cfe0705f27b2d7d5b122813e8d181bfde04cd44f544d5956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce341f4abf70bd8e7f956497298b8aefc44dae3dd97b803ffd657be4e5f4174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5893928ff75ec7e5aa9049577ee1d17bbd7c5f25bd0b1cd6df522e3f93f6e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9124c7fcd7583f7be0650e1f2885178abefc24b4c03944c1b50a181dc6cb6612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f31104c0af9e61ca383221d80de9bdd8679aa5e89eed9ed3fad3c5c9295a650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14cfb31766afbad5b12111fe0344d66e71f3ca71f9e2bdc0e35d51ecb4ae1d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e905389b79b16fe3d54b49561c4849ba920d09303665d94011362c41b22aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `120cee19a074d66cb00bbc9ff1080e035adcaefa4fadf523de95c7ddcfb22d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931bff9f1cc8ce99b7149e4e6019e58ca7e747918d7b0078648b3f84556f6dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edc396329591671bbb2de21563f3ea7421e63248cb56b857cb796d850e8ab4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd30214c541f6ac0434b49c556dc8bcd693eb7de7f20fe381653674e6367fc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f39c45921a32a95b6162680212ee63e2ecb8e9f7c7a96e29d2a64b98713ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db68d2d30d10f77a301aab09417c46e279b2b9c6ff252776c953e7d3b5419923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1c459fedd00ed04098af2ec235e7c21b6e4c59ae3e1ecc04f2bd71963d4da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `172c8ef4354c834faf06501d0360cfc82a83de7023a1e53f7c2387bd2bec9b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6190e0a6375d1f2bdca71f9220485987392764dfce35e65e35e2e268ff70c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6581fac421b1d4bcb7d85f4c151a8525840b0fc5af92983843e117d6f5c9e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031cc16cae0b7056006d737e034dbfaad27be28fef73ec463798991584614f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d499d0ed1a00856001f7ac2f07ee2c00aaa791ba53ef2e3f7578b98372cee5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a5191e8cd7ce29b10565c7ac62e6c44ac7897335bd162120d928338ad822ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51c0bc3cb7c432a0f55a0e62e50cf531106cd516cf090da66004983e937b1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb39a086c0037a4f1d5ccf453f54cd076b283c8c1bf9c0cf1aa202bfb499b248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d42b7ec1bcb75ce7295d935c1b463100cd30c963d5eb023d52c4ef76276461`.

The stored scope position is distinct from the declaration position and can be negative.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
