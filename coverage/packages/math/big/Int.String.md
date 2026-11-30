# Independent review of `math/big.Int.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `bea0a604d7af883e26166083553787334dc409cd9ca5aec3860c351588799b57`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23b1ece8f55b4e20f377c2285bc52ca2f8fbf4fe4b13ce61576a87628630a446`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7a6c1ef1cbd136497bf9f7d37b3b4f491a6427916ebda9fd6899de2c8b8db990`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `43c71554815205ae6265c7d08087c699fe838aa57009131f48cf2c7f96e82d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195d55aa9e9fcaacdb9e8b0f10a14880539eb3964e97f20ce835aef8a1083dd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e7d409c807fd970acbf075b61a453e3c7fc562703738ab225e46c1e30f42d3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4715973a11f91b8ab3b9406a8081ba5106805ade1a263e4718cf173415076e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4149c3398e90e927e691afec9553e732c9a62aea84ea7a0c4f0c92593b2ec68b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340d56c219e4cb238a685bf801d73914ae05a17709f21b8d57dbde1eb349b20d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d202cbe48cc40a52dca8e26858f0894757788a1dca7ba4b9fe06c93f6bc407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0388816b15b629b9b3fe077b5f50e1183b1624959070064e67f78fe4970cc1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673b97ba64c7b194bedb5145027b99ee7477ed7950b0d090ecc43b233a4825c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245bed28b734175990bc75a877db52d04c1b6090ad95e8e044060793fd35ee8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e07b8eac79b21493773e702345262c9bf0fb855d7dc1a70816972d1ae500af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `256cecbcfc10356fdee5bc1e2662a7025861595dc6d25cc971ab0f3d8baa4562`.

Returns the decimal representation, or the pinned nil marker. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `a12f5789bdb044c2522851ae384cc09795433c56c5b7dbd5b73c64d57388a42b``
