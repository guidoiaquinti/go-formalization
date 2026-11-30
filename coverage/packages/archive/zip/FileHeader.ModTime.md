# Independent review of `archive/zip.FileHeader.ModTime`

**Verdict: FAITHFUL**

The source uses only the two legacy fields and returns an integral UTC instant. The theorem checks the DOS epoch. The Go overlay initializes Modified to a different instant, and fixed controls include invalid legacy fields and normalization.

The author scope covers nonnil header receivers, Gregorian UTC decoding, and packing from projected civil fields. Location object internals and monotonic clock implementation details are outside the Lean model. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,150 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls passed. Packing the local fields in SetModTime disagrees on all 6, and rounding odd seconds upward disagrees on 4.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/dos-time/review
```

Evidence SHA-256: `763262b675663ee5d7dd179a84d966a0d8ab400ef0ff3ece52a25368ffdea467`

The direct native comparison uses the legacy date and time words and verifies the exact UTC instant regardless of the modern Modified field.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 63,150 rows using seeds 17, 2718 and 65537. Six fixed controls passed with mutation disagreement counts [6, 4].

Previous fingerprint `51d40acb93e4f7dad41e11cc45c040a61f426d76cdcfc8a5c586228655852890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9110294af47bf177f5fd47d2f14013376487cf9e44ecc05a7d12917bf0eb6699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5203d05a607f32660a8c1d8ab3ad7f2ea0ddb5643b01db6c038f3351d283d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77282fca1bb6ab20da56dad587c4aa90d66afaad863771a745fb1ad55ea304a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a509176e9ae381b4efe559500a8d24343818e083a68754989559591703b0e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad28b49a87051ace8defd647f0abcd9c9578105f4318ae8c019fe3f926fd6d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74839f7fee25d37ded8c746b20aa457f1297f00843683b20ffaf0cfca550ef45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5bafa32a2ead2b15721c49809a2774424606ca33ade688b25c1adf1d6768e82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eba188bb63110abecc4d19a0d990e813b0c64b3ce9951fbd332ef8d226575180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd31e74a3c114259604a56c24a09d065c9121be07cdc29799a326578bc6086b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5ffd9feefe4252e7392b7eebea910a807c5cf1235ae0b0506106ccbef62b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052257cbad796f3b4ebcd9d58445a9f6722a57750d32ccc9608fbf2a645e947b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1d533f49a71a3b06325c941cb5d7857bb1a33239724e89d3e9ef961cf39c7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eebe0c6e46306e511ef4bc20922270dbd9da1c921100621318a3a895b84bb37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05dc36af2ba9a6af612cc1d3768aad7984549f255f3ca4a9d3494f7dfda5481c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66105a526412f2ebe01f8a5ba9ef7714cbb53f13373fd4cde67fb8a41d8b209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088b18d2c96545b6373f36257b4adbb089ac4f35ff7c0bfe98f06bdab9b3e404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073ddb073a408fe0ef7e7bcf14f73a19ffed3410bd4ed7a3842d5800d53e9359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899ab841a7a6d338a02c0ca2a3eca4f4c647a9e1d479a8bbde67e820d5887789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7545a747aa28d33d0485962559e3673086f37c27b9e8c83ac50af2d1105ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccbde1d3fbb11a4d8d3a2ff99f82ca11bd0e4ab83d90eecccca2c5bfe9b10dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb72566b6934df1ee35b86e6df87804b62aedd93c082b04a54d10aee7824ec43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db23a08b36c0adb3b0ccb97e21771ad3155de19f0de285e88ddf1378bbdb807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2c0c6459ac31c32ce948d2b7b347f66d936447da8d021c993dedfa5e587152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee03af5849bdb826493c81ae363cb0c2cdb8a8058718bbb6ab2948c7f1a5332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd540ebd49bc7ff9aba89689b56afa3f4a323709456b6bb9ab6df48685158a6b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
