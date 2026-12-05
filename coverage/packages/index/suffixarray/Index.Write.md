# Independent review of `index/suffixarray.Index.Write`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem requires ten bytes before every offset admitted to a frame, preserves header padding, and cuts off the exact offered sequence at the first failing call. The independent reviewer found and helped close a gap in the initial reservation condition. Using the encoded width instead failed the repaired proof and collapsed two suffix chunks into one on a valid 8,250-byte input. All 61,284 native rows and eight reviewer cases passed.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Seeded checks used 17, 2718, and 65537. Valid indexes constructed with New in native 32-bit or 64-bit suffix representations. Bounded texts up to 44 bytes plus fixed ordinary one-, two- and three-chunk boundaries. Writer records exact offers and either accepts all bytes or fails at one selected call with a fixed error. Source contents stay unchanged. No reads or decoding, writer retention or mutation of caller buffers, capacity, allocation or arbitrary malformed indexes.

## Prior review history

Reviewed author commit `105ed8b` against pinned Go 1.27.0. Empty indexes still offer the zero-length data slice after the padded header. Nonempty indexes reserve enough space for a full varint before appending another offset. The 8,247-byte repeat fixture gives a first payload ending at offset one and a one-byte second payload. Its second header retains the `ff 01` bytes of the previous size. Native tests verify exact calls, intact index contents and error identity when a scripted write fails.

The focused replay passed 1,284 fixed and 60,000 generated cases (seeds 17, 2718 and 65537) in both suffix representations on darwin/arm64. Eight independent traces reject nine incorrect observations. The empty-index theorem passed the scoped kernel audit. The review covers valid in-memory indexes and writers that accept complete offers or return the selected error. Decoding, malformed indexes and writers retaining or mutating offered bytes remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/index-write/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/index-write/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/IndexWrite.lean) · [Comparison](../../../../difftest/index/suffixarray/index-write/check.go)

Evidence SHA-256: `e88406c1db3d34ea9b091fbbbff09f20e9a23205ee1fbdaff70dce9a40c8c88e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d13cef356250c2bc13ccae42ed47d65307cc164c4f335597b060c7552a8395a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c99ffef1435d3ed0c7cd3f49bd18d72dce0efe7e4f0a7a674ba5e1c1fa4cfab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `821b0b9984386a1e90dab6f59a49f91afc1fcad06eeace2723c43da2b436d274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f4ce8d2c0e835d25e2159ecd8478bfd29f0d10100e53f0a77158cbbcda21ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `159876f2e94375269f051cd574c702e46155df2ba01a920fe53c0cd9c5b499bb`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model carries the previous padded header between chunks and stops at the first writer error. The native overlay reaches both suffix widths and records exact offers, including the empty data write. Eight independent traces rejected nine incorrect observations, including erased header padding on the second chunk and ignored writer errors. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,284 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6d4bde735bd6a010aa0a6d9ccca8e7ee64120509da510c22d39e662402fc4d16`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
