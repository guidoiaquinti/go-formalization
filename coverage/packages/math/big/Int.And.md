# Independent review of `math/big.Int.And`

**Verdict: FAITHFUL**

The Go sign branches implement infinite two’s-complement conjunction by operating on magnitudes or the complemented magnitude minus one. The theorem establishes idempotence. Literal controls check mixed signs across the 64-bit boundary and two negative operands.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `e15e7427fad53ee0ac0ddfae96948649735ab31cd3378a5490ff4eaa24208ac7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f17c8e2a86264e84de94b00145524db59e551c9c07a70dd9dc278bf3182902d7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca2e2d335795aae018a3670f83518de1df33321ed5762093e7b03e83420dddcd`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a55bfd6aa6b493ecfe6fa97bb68e61ea3c46c5740018a36c1a2e1e840499e113`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ade4fa851e0488106b40df739cc94ab7c6f9e33a9a44903851189cd08d93602`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `86f3d34b99edbb370ec3d8aed98d4dc67bf7b47e08554fda813a58e691da35e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb6f010a6487af07f886b3ba33075dc0d26c5ae38658a07f192ab12eb8506969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83eb97da83280b708ead61c78c0d6e5fa68a5b81ddd9964b11af847b29be1b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b29fb7e09c386bf5894fefa98212993e2e2e17bdee81f88ef4827dbe809b5b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb7a0f2e7e89251f06490260ab8404a3aeff6254af2a8d75d8008ce66c7269a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb0a6414badceea582251d6040361d8d49f79e55f5e89205ba7a7ad277a2caca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `807c3585384a330a01130cee2b3627aa4f07fe4656498ef8b7d44062b6186a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d5aeeb6ca0d603a1563438c2a6e495b2f13b27edf8deb363fff3b3455f6d0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6e8bec8a4de09bbdb0b0bd1696d05fe855a9fc5d1176304a1f6a55e8262456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b527a61f2224070fa737f14c079676dbb334ae6e72f4cf0fcd969f4d1a9dedb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a17c9642ea7a27a73e5b48c63d5be17b19e86dc074486ac191ea6e38f1288b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0eb95a3e111f06805f0a8ef2026b4cb180dc3c4ce1e55c1ce3298b06c29b6c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c212d3c208346076abdf54f75a4fd865dcbc6acad83d448bddec8935448356f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5cbc41f6662616812130745448435a190b7a5b3648a0ea4128abd4b63fe90c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9955c32311c1f4c3a7f23546331afcfb7a8f674ff0e65b55dc2ec35e069be259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad59734b3446edbbb3e1e6986c2275f8137e5f4bcb8604611fb515da6fee6fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a2a6318fc1b605d3c60e3044759d40181c5de06be27199e410a6db6cb5045e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9e83ab99483873fa5f3b0f91012880cac4788a0c298ad65977a183d39da0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa90df289f7accb85f4a9ebf118a138c4799d5bab591347d3e910675be0ace1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71fc4b902088cfcb26c28b33a38b0e07851719ad27567d0515549f8ba7391b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fdea3caab5731ff2ee9b936a200b21f57ce84245502bfcc9d1a6b44c162e9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc4aa5c70899b9ce0c0dfe0613c0d18484e58cb3ee1a5a1e771e2dd8cf27ff1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b300a075902a24f5a3d401b3ff5cb6cad083603ae2d49e2f3b25691d7f609f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddd60fa773cf2db782c75209e90ca529d4af2c5732d07eabda4de79773bc79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e577f3f464aa2ede9ee0703cf032b0c8f149b792d2a711f95d8bbc1205ec6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477789323e3ac6691a5077949992caad6d1b47a254b2aa4aff4b20b9999aa649`.
