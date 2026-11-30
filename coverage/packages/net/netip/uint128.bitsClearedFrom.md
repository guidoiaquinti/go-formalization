# Independent review of `net/netip.uint128.bitsClearedFrom`

**Verdict: FAITHFUL**

Evidence SHA-256: `d82e0d6ef06383c54ec2a44a664e1277e78f4056cedb8027d8b71bbac6c61ac4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c146e655f29c29199c2efdada9b58016dfaea19f096fe60d7e17c39931cfa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ddfb69b60682825ed4633f8e244e9e8de217193deb4a4f5f1a95bef376d6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457304ebeba8897cf30b8bab5bbf007d731e7b3480a3c5f74a4313960607d195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2ca93b53b6b4c9448d785f11f8e0abbfb7800c5237263653842f547d3fe0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4a6eeed75ef1401b3ae06c64efe671a7904ee7fcee6a769754890adc5671fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86803883a540588dfee98af84f360ddb5af8bc4de52ee134c28b32355e32aac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a4af2b979461764893103ba1243325810e17f3065b481b6999fa0f59745ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e3da4b6f77ba703f3c4f98c64a0ddec9e89ccc185e9415a064db958915665e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f634686a8f283224dcd6ea59f3e5751a863174fd8b8ab4c12ff7fcf165e4ad1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a870cabbdecda83ea13d17824324cf70872b1eec9a0381a2fdd5cf49d8c1718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f668b71bd2d750ee8359903073d30690e861f8a3171eed1823649018dc3eb7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `688008e9af99c0c11937f1c6dc962f4e0a357ca18ec29ec5e5d0e352b81ae448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a4f38390d5bbe327ef141a2ca01d563b4d34ee6fba2f1a5388b9b77cd8fee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e29faa7f753d6585d5c44ef730a9dab75949bbcee3f39ae0d977d1e4d26f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744c485ab0f303f12e48582164c89370933c2086acd29046d5f46f4c1db8d358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71f6b269be6ce78fd87b3ede3f056ae7fb1af349be7a4a9e6fd3721959fdd5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b3b2bdf8a4349d2441fdcd830de5aff2a358a6a6857d312e4b3afc639913dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46743260911835898f3fa05de1ccd1f10d091d7b54725f2de6592b599cf25162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f99ec9629e7adfe861e989edd299b2db501697c06982f14b2aaf5373bef3b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c018a852c9eb5aa3519fd8783c61cb2f0c365b27ab45903244b21ac14d9b85bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdec4d1d9e9319a3cbb0c35871df99c02ab95a0fc911f9996bf515512d54f953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3166b808ef9053967c8da90990782b02da31f84109200424d55c9b6e7a730796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a988846d7f1aec0439d02cc919b851959ae757549c64caf353c0c71f683a7f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae53adfab5119b6b8847eaff0e72ca602c3ae787d26c4463d0e789435595757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4075e31614e630d520056eb410c2c66e21b6f4c2da4926d9cfa6d7c9b4e2f9ca`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. The source ANDs with the high-prefix mask. Bit 65 preserves exactly one low-limb bit position, and the fixture rejects using the mask complement instead. Bit 129 faults.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source retains only the high-bit mask prefix. Setting the low suffix instead failed the control at index 65. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `2ea7001e5e79534fc2532cd68c01cc0b8424a77fd6ad2d64285765111c0ee5f8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
