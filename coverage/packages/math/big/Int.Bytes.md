# Independent review of `math/big.Int.Bytes`

**Verdict: FAITHFUL**

Evidence SHA-256: `3234713082bb8f637e197c91895e4cda96486936c34fb6bbde8a4ca9d10c9552`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ae6d691bb4dafd846229c1e6fd65090deafd966f111f492fdfb0bb3050fe42f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f95456ff7cf81618dee332a2131e768a96336859206d3d0b04995de18cf464b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4441e7de889e93236e87a2dfa55f2e44c7e648550ccb5ea40ed0fdb4048e5a08`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9353d88ba611cf87fabed0fb0178c0de93885441f100d47b148c602dda5c6219`.

I independently replayed 768 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `6446c5cbe0d6c2001d1e8bbcc916a738f5b66b359a898c9cff9fedd36bfe390a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d01a7a41a3148f0de186fae1051b7e14c4d081716fb2c4d38812c3084ec40b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c7639bfdf5b8eb45803ee880e8528564ffd3cbc0457d60348a3f2ddfbfaeee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda9cd42f87569a7cfe38f0eebf00f75f015bb314df51240b8df423d7669b7f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1090a445560665b03213e66f9db1b72bf6f713f5acba0b0804b0c2a052b02b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6251e41cb37c8433ff6bb91ac7ea095d4058ce10d98ad867f2fb37532f7f08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98106cb983688e213021044534533439f9e0a76715ed1b28ceb3ca306f8a205b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f501ffd811ae36aa873bc4c8a7fc313e2189816b9aa011d1da12f37bf2f007c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90fb9437c77b1ffabc636b919f43cc0c0e20782db207f6d860ff41c98c88896a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c503bfd3cc80817e841068c5602be0b56eff9661264348f56a4489c1dc2adfa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177e64a499e64478a7cc542a2b094732e751a0580ca5e31c2a32de8eb851d6d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `925cde4e99dd8b677bf49e1dc21ce8bb17d194ae8eed0d0364f10012095475cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33ad43257add7d4986ca5513c6bd1d62868326bc1e017e354c7e6e1a24c654b`.

Returns the minimal big-endian byte encoding of the absolute magnitude, including the empty nonnil result for zero. I checked word normalization and retention of original backing for Bits and SetBits, unsigned receiver assignment for SetBytes, and big-endian absolute value encoding. FillBytes clears and writes from the low end of the magnitude before reporting a short buffer, retaining the low-order bytes that fit.

Pinned Go 1.27.0 and compiled Lean agree on 768 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise little-endian word order across a native word boundary, high zero words, a leading zero byte, retained low byte on a short buffer, fixed-width zero extension, and a nil zero destination. The reviewer checks reject a changed result for each declaration. The review covers ordinary bounded magnitude conversions, identity, and short-buffer behavior. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-magnitude/review
```

Evidence SHA-256: `Evidence SHA-256: `fd7ecd9e4f983cc8a1468ae1a6bfe7a0210a720ac0ae97858af53868855b492b``
