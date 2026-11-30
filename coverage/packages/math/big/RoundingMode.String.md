# Independent review of `math/big.RoundingMode.String`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The literal controls distinguish named mode states and an unsigned decimal fallback at 255. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `afcaa767267b75c75f3e25ce78726b27e035a52c1f75fb055e0920d9bea762d3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `19fb8702e0aca4772e4d9058497cd3c7de310a19650e85552ad348cb2c5b81c6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a065f4628c09060c829aaa69c80398bedc1e8943dd1b3d1e02cad396f014c804`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `364fec7c38518ba47d2fd35697c321db0cfdd9533cca2491ce0543e5bc58ab7e`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `8ea0546e6c5d7d9ca5393be12716317e8bb2f34f7d7ec2daf74452e9f36b9960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `578611d0a4d8edb541eb08baf9af352214afa4c54595c70c62cc40a397d0ee10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae665c1902c7ad375d7b5cce17ef255eb242a1d0534d7177ddfe0019c048264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fa0a6b955826e276f9ed85ac6c12c7891022c2d1b4c43b3ae470c8d65f3c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27035f23cb3fd001bb3c1881e2a5ea5d973dfcf527463cec4049a0d59d387028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea7afd2583e53571d08b1ebdef3a725435eaf0a1d9c24840b6e6fb7591581bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d42179a4432eedc75475e49b9b0b19aebf823aabed1a4f7da3671f0d7b2447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f04f27ca4e0e23524258c2fb61a36efc5ffffd1ef6a86a4b667d293f2160b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdc7e62de57be35a3aa5162191e645e8984df97b1507890416a3ee3660e1f435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec453fba0554d5ee4caedb139f3616c2f653f999b276591157493c5eaf99e3bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e3d13ca3802afd60f7fd1a291a63f86df8d145eb634838e76cece4d1f776f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ad91ae0e9d23a78868f721d58d1f4177fa5d9203b43323e22a24aa17f713d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4241b436ee41e1b4d01c5d82b299a9ef3691b2ea1a3cbc4841ee2629f528c7cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `debad14beade1d74b684f6379fddc42a8959173a8505b68115fddb485eb1b89a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87435a10b55778761fe530d934f91e904c01dd1424a05fd40be6d838136f881c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d2735feb78d2ee4b823c4c5121a32398d9165ca864b17b94641eac01451212`.
