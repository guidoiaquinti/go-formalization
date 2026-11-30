# Independent review of `go/types.Tuple.Underlying`

**Verdict: FAITHFUL**

The source returns the original Tuple pointer as a Type interface, including a typed nil. The native control confirms that this interface differs from untyped nil.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `9b6774136c77711d25eb795e970b508dcae3d459ebdd1e3b80bc400e5954bfd4`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `c898e3d913e2699ffdab5d7c029da3d84feca799e2d6e08a9031695c79f50318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2677e4776089c1e22f6be6b4239e5c6e9e2ab39d89f9df5ed604505f23a31ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d69728cefcd925b5155136928652327d265bcada9225cb688b8c47a07e9cff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc98a7f8ed1504769444cf4993142625bf096025edb86c9e43046f1dd27bd985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55156c1cf795fdc71840ac6453d49bb0e64a6b7eec7af9e2a1aa8fb3a210869b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `badb6955a3cc75ea91eaf030dc9cda4b8f9dc07d5cc64b8629a6e262679483ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44795ca745f7667d10bf2bc6adfd8be5272ac81fa8ee09ff1d42e1aaf37d77b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ba5af60a4ea975953473098ca2c2a7a560f26436f033f1b50961cc855e0d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7dbb8cdde61e114caf8a1652ef95bff670e7a06435f6de86fa8b7266e774d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29a69386aba67f4531ae4ba1a8260ad80152bb857dcf25ac63c3128e1da3012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaaadc5451bfa72b7e95eb807b0f11198dcd26d3b015d3783ebb0d492b468da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145e1a11cf81f5d7e3a1bb3ed347f041e2ca32a2f2ba99805068b3f8cd61a3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78db36a812168b691d20a9dcd575e328fbb8322ddd601139ef5b47528ac24f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b774aec65ff19923595b3923c28d3d48edda4e7de74ad9fad34129875f1100b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cdd5aa975f9544089416bd64823f7ca498513f65efdaa600da4016506f601de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c8e279e8d5e1fe09e9b533f96cefc4325476219590cac31354e8c2e1103529`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49670dbe5f1a5a821ca492abcda76ac9eb116d0d0789ee007df6ed0711425afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e3a44d2fd4357142886fbf698e3c08d3994509aa04f5d9346591f113a0adb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f021bae31ead4d502064ed8d9fe2c20bba552ef988815dc6132ef2604aeda6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f71aac69b484d0586a3f690faaaa7f045d1b0a0895e064bff1ea001676f2d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb8e1d40a81edc7b6851cc426d703390fd9ac9384653bc89ff3a265781143b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3feebfbf924bd949a5dba7f1ff687fa92ea6decbbff8dc0dc79fed58f0a0c6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4de1a95cf9146db4e3e389d314e2e9b65900c63a6174ed124730bfc9551ec301`.
