# Independent review of `encoding/binary.ReadVarint`

**Verdict: FAITHFUL**

## Current revalidation

The signed result is decoded from the accumulated unsigned word even when the reader returned an error. The control checks matching read counts and exact native errors. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `8ff6930d8805ba37e54f8a44c4a6a49eb0b2ee505cfa1fe60e9f51667b872d11`

The independent reviewer checked the signed mapping of every delegated unsigned word, including a partial value paired with an error. For an odd word the equation uses the natural-number half of word plus one, so it remains exact at MaxUint64. It preserves the delegate error and byte-call count. The replay passed 65,124 profiles and all ten reviewer controls. ReadUvarint retains its separate proof gap.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../../difftest/encoding/binary/varint-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/varint-read/review/main.go)

Previous evidence digest `ebd4b14e5da7047f9339d93f0746ab978306f0e3f48582ed9ebadde49bb931f1`.

## Previous HOLLOW verdict

The general theorem determines status and callback count from ReadUvarint. A single concrete theorem checks the signed value on a partial read. The registered equations allow an implementation that preserves that fixture but returns zero signed value on every success. The successful tenth-byte reviewer control expects the minimum int64 and distinguishes this omission. The signed value needs a general equation covering every underlying result, including partial reads.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 5,124 boundary profiles and 60,000 seeded profiles across seeds 17, 2718, and 65537. All ten reviewer fixtures passed, including signed partial values and unchanged reader errors. [Model](../../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../../difftest/encoding/binary/varint-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/varint-read/review/main.go)

## Previous review

## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../../difftest/encoding/binary/varint-read/check.go)

Previous evidence digest `bfeb48456e1e39b1088016e56441776564a420fabfe0d5860eab89238879be7a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `75c2c0ec3c3ee2ba9af5203b999c6b3d04d207dd41ebacad31598eda61ad77da`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `09170d1c91e3f34b1c78755fdf91a6115aedf445f9c83d69b70061ce08ca36bc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fbeb0cfb4c6ba4b104210ea160837c921ca862084ee408de1e568edae579202b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42912a28a1e28a995efc9ba120b6aad57bd79e7d813628ceaf14d9f9fbc063d7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59e29a29275cb0bbc98287e3652bc3db10861371bbe1c6997e3c370bc0168748`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `173d95c31a58529dbfe03efc311ce2ea759114914cf2d9a55a7c9ff205009659`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1d87c7fa60d540c63d82c6fecd62202549e8c1604a4f6ecf9e7f71f53ac75259`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `870d988e5c7d143ad698e5a4cdb7d2ba81d39c05a098fc880350fdf2aef1391c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1c53e0b0671b9985c0dac9f26944700463b0aaf2391389771546df1467a01108`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f4d5e4b8241318c907dd04a69b879dfe9df657f41172903418c08695d73824f8`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `24b234b1eb7190234a9b5d35ed76e4aac1aacf8b2a8c1bf41e7c5c44b179226a`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ece72cf64dfc235a2494d9344db97d41c274d0fe0621cd55c6a9fdd31a06c615`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d2ebec16de3434842e822771a3063ce687f8e1e11f4550a92a4152654b063176`.

The signed wrapper applies the same low-bit sign rule to partial and successful reads. The Lean status theorem preserves the original callback count and error, and the partial-value theorem demonstrates decoding even on error.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 5,124 fixed cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. All ten control fixtures passed. Rejection counts for the five control mutations were 1, 6, 1, 1 and 2.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41d81b503f1e2f43db21788fb9e75ddc32038b253551738979449a66ae774cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d1ac6a2eb75a036547740bfdf2c9695c3f1b64ccb96ada832ce351730cdf6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b79725f8ad8a3c106db2e78f7edaadb4d697aef99d25c7de8787ef7ed7c8d4f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f081bf1e0fa841ba59d3a30a4abd9d02be5150782900c4ec53f44696eb187ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433788c9f4b92fa65fe693d1f42facd0e64c8658f385e5903314f2f953430304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824cf6b0dd75880f6fba984394377e1f478e53c7a143eeca7d1853b70bdfe1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b5526116b766d258f64a7d977db4fd37a4613602dc2e7f2091b6378f52fe02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d2552affd683468cc240102b8b761484029624a2cd7f870c16b34eb931a7ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4144f1e12c6115a3c8ef3e607f46eb6d4c1db451667145a8da16f1927b880c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5d1d4661f4524f2749179093dea98ae4311485b5bfe65b506edf83fff54c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c306eff258d31b5e63649d36fcf0011d78f03c47afba3fe0aa95bb963aea7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2925de2b06eeca8177714096e4ed09d84f05f3aa9b4170f337b25d20ff03b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0e8564037b011a150e80d4658dcbbdb70a0f7b026c6b3e8d2dfe532f4506c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca26a3e6c44298ad5dc519a8a8e8fba39f157ee3f28b708f74390b7c99ca1bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2d836abf55262c96359a9643534c67b7c97b18e5e5adb8481e3ff21a9ef89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f0d79212f3f28ef9ccf52fd940ecf0ae5d8336eddc2172bb872b409a347eff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138ec41b45a041ad5a5452b65788b4eea0b67165f46f0a28a7dbdb9dc00fb5ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef022bfb3b4551c7ef5e0c28bd5e37aa763e6d8fc6860c2ebdf1228b8f377ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd864546ce8b9ceb65032ee3a8b030d3eeb53bbf5472941352e87b4c4f459f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f8bbb34875b155a9a91d488db207eaf166634ef398efbb4fd7fb53664bd6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e899de78101fa01ddd9242e4fdf6171e0dca380f87fd2a80bc79dd60a5461e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3463188535110ec481dd3e698dc013106b3a392c4f3a2a11c7e5d4264a682901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32fa17aa4f217f39994657ab698fddc9cc97d4c73a9cac1821c00bf29d47b701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d45eb2d6153f8e6dd6791fffbbd104c00dbcc05b91d593ba0d4b2dcbf20c865b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2cced67dc66f476d202a6c0442a67f63a86393ee2f4f7cb03b1224d8c4219c`.

Go 1.27.0 performs signed zigzag decoding on the accumulated unsigned result whether or not the stream succeeded. The wrapper preserves the underlying error and read count. The independent native check observed both signs of partial value, exact custom and standard error identity, the effect of the tenth continuation's low bit on signed magnitude, and the valid ten-byte encoding of the minimum signed integer. All 65,124 author comparison inputs passed, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/VarintRead.lean) · [Comparison](../../../difftest/encoding/binary/varint-read/check.go)

Ten independent native and Lean fixtures passed. Replacing every signed result accompanied by an error with zero failed six rows. Both tenth-continuation fixtures disallowed an eleventh call. The native control provides exact error identity, while Lean represents categories. Arbitrary user reader internals and panics are outside the scripted reader domain. [Reviewer control](../../../difftest/encoding/binary/varint-read/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `0b88228410f45498fa5956d163521c83e2166e84e089a65c900fec2cb3d666fd`.
