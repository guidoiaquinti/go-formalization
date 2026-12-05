# Independent review of `encoding/binary.AppendVarint`

**Verdict: FAITHFUL**

## Current revalidation

The signed bit transform feeds the unsigned continuation loop. The comparison checks the payload and original backing even when a write precedes growth. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `1d6a41d398fe7b5b1c3b8f550f302527308bb1f926a33f03a3df7e18f28fdda6`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `59bcad9221a8e7ae87c07784b5560517952b5e882dae96effe6963227820662a`.


## Earlier revalidation

The independent review checked the exact general payload and prefix or backing equations against Go. The pinned comparison passed 1,070 boundary and 60,000 seeded cases, and the reviewer control passed. Go 1.27.0 darwin/arm64. Sampled seeds were 17, 2718, and 65537.

Previous evidence digest `53db71b20e4bbbaf358274617197ba6ddf3e2f49e52cd0860beebacb4ec3fc96`.


## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintAppend.lean) · [Comparison](../../../../difftest/encoding/binary/varint-append/check.go)

Previous evidence digest `3b1857ae501330cc9743dcbbd052f35fae3d640888403244144be440094b2103`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `611078394f7905f2c89301c37e618d016dd788acd2390dbbf7d04345fff77778`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2faaabaa7a346fd6378b3f1bbbfd93f9664b274366010d932eba38193109281f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ca042a6385b281954f36532036013c4f11c23f26fdfa83c927c0fe8f8612085`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7e5a794b2d2a1e6001f6bf66d44e28f39b419e4c9ea2389038adb15cd2017e7f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `61a07910edc8a9e8029215bdeacfcf8af42873b67007de969a4717b65c997c38`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ded7e8804b73db2cf8bf36691a364a8cebe70fbd3bc4b4c37c7670ec82f61a4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `702f7e62082179d3dbe39bc8f002ddfee70a583ceffdc7878b71ca495d1f3c24`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9760c91eae3b607c9a2c4b8e6d7411a3ed4e589e0582bc975948187e7be932a5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a783dbdbcaa6f8adda81ec6551a8a616b2d2d7e3aa0feec5aaa37660cb85f8e7`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `264d80c796be1753441648f185cf57a4abaa76920858ef21f5b3d538529372d6`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `3716e52aad077bbf6398d9bb767cef9aeba1d029a5fcc1e4287941f9d427f80e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b9c70d874c1a17e29c85158350fdfa8530f7e007bb559931b22ec0417e63d7c4`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `951a08bdd46aaa70b25c04eeaabd426c2ee562527d4268eb5be8717ed03ed135`.

The byte-at-a-time append preserves input bytes and writes the available prefix into the original backing before reallocating. The Lean theorems cover the payload, reuse and original backing. All seven reviewer fixtures passed. Reserving the full payload before writing failed four fixtures for each append function, and omitting the signed fold failed two. The signed model follows the fixed-width shift and complements it for negative inputs, as in Go.

The independent bit-position oracle, pinned Go 1.27.0 and Lean agreed on 1,070 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6932643ba449667e6157118ce36a4f06f9935ee8223526c5b6c61d96ab433a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3240130cf318fc15b40c6893367ed9c38f3a2ece8164bd0b0735451787ceb4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a5798fac648530a6f4f120fb427f27c5f91ad1ac17379a816bdf3e41bb2854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0c00bf54a3b2d88f2ff20e200d2f2edf85dfc814deb57fb7849709b6c80b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edb2d6b92d9e3ae9a77e8803540e221a17afdffcae0cac3d85433a189b07243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc410b7ebd2453492c160876e092693af538cab83e112eaf5948a71984cf86f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `264ba1b34f4208c43baf6f176fa696ab013ee43f09f37ab5b187395a8fa95076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5240c23c112fc69c9729da28c4eafc46a98fb0da31bd3b052c107a7afbc57713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d38ec03ba9583cfb9432eaa33cd8a2fe2c389e5b79e404c1b16601fcc56dba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00b2dbca501cf7438e51705e93713fa2c879a943f2d8262801a84f10216cdee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af6f65d82862f03de803307284e08710a970f3d2d655b205de8430ea214fc7a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74c659864bc7b722bb229a5e8497ae89458d5f59c8cfa52f9e8ca9f43c3e8b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b43e3d620d170c5b69815760c84078c61167e57fe4792c13d5d88bd42659579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4941b0339d477e3a19405ac5bc3c56fd2dc1d6cafe9a300ff4b833397d2f803d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f84e523c52ec860ab9ef3046fe20e5cf7ab0d0d843b1bd440ae9627bae49d82c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100dcee101a920615b39b34e6c7de613dd559d94ca7db69473708ac5ba6de5d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0561622862e5bd19692f7c7f922ba7424a5c45d2a0f428feb91ff92b35c74b7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6210caaa7a3f134d576f8a5a771defb2fc2416013248e3f0374c08a525f72570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8f27aed634af00d1135c772aa4a04635a05a975149f7f9f481cf6c911dbdfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6eaa02393ba65791519f016b23653a541fb495cdabdec256fedcd79f22d856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c9f279f14891aa62874bbf407e00cc27041374ab30b9b4ba8a98283940d2aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923e34be95d49cb7896e4bbec3b9ab95663ead02309697911972f4a06288fe2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31dc736f634135e119cfaad52f31537cf3c82c21abbe97dc43827870ec09955e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8897213f3bee2602b2867a63e0afe7ef536e9c8f85a121561f2b6eff384bf0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06993614e3d61d74f12522f23494b3eba82edc63621c9426da0614eee0e1b991`.

Pinned Go 1.27.0 `src/encoding/binary/varint.go:91–97` converts the signed input to its fixed-width word, shifts left, complements for negative input, and calls the gradual unsigned append. The model uses the same fixed-width sign and shift. It preserves original backing writes made before a later append grows the destination.

The author checked 1,070 boundary cases and 60,000 samples using seeds 17, 2718 and 65537. Seven independent literal native and Lean fixtures cover nil, exact fit, signed threshold 63/64, negative one, minimum int64, and partial growth. In the signed 64 fixture, one spare byte goes from 55 to 128, the returned buffer grows and contains [9,128,1], and the preceding sentinel stays 7. Encoding the payload separately and then bulk-appending fails four cases. Omitting the negative complement fails two cases.

Allocation size after growth and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
