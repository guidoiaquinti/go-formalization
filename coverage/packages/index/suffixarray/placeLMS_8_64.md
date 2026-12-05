# Independent review of `index/suffixarray.placeLMS_8_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem connects independent LMS classification to bucket placement, exact count, per-symbol decrements, and the final conditional clear. Clearing the lone marker failed proof compilation. The paired comparison passed 69,852 rows and its six controls rejected 16 incorrect observations.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Seeded checks used 17, 2718, and 65537. Ordinary valid nonnegative symbol texts through 44 entries and equal-length zeroed work. Byte buckets have 256 bins; integer buckets cover the fixture alphabet of 1 to 256 bins. Frequency may be nil, initially uncached, or contain correct cached counts. Native checks all work, bucket and frequency cells including two spare backing entries. Malformed states and other construction stages are outside scope.

## Prior review history

The backward scan carries the S-type flag over equal symbols and starts with false to omit the virtual sentinel. On an L-to-S boundary the scan decrements the cumulative end of that symbol's bucket and stores the LMS index at the resulting slot. When multiple markers were written, the last write was the leftmost LMS and is cleared without restoring its bucket slot. A sole marker survives. I checked these behaviors against pinned Go 1.27.0 and the Lean fold.

The kernel audit passed for the registered literal clearing theorem. The independent control compares six literal fixtures with both native Go and compiled Lean for each of the four variants, checking nil, cold and warm frequencies, bucket and work changes, and spare cells. Four wrong expectations per variant were rejected: leaving the leftmost marker, clearing the sole marker, skipping the cleared marker's bucket decrement, and losing S type across an equal run. The differential replay covers 9,852 fixed texts and 60,000 sampled texts with seeds 17, 2718 and 65537. Scope is valid nonnegative symbols, disjoint buffers, zeroed work and the registered text lengths and alphabet sizes. [Independent control](../../../../difftest/index/suffixarray/place-lms/review/main.go)

Run the control with `go run ./difftest/index/suffixarray/place-lms/review`.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/PlaceLms.lean) · [Comparison](../../../../difftest/index/suffixarray/place-lms/check.go)

Evidence SHA-256: `889905b1a49870a66ff69872e0ca77d41c7c1cf38775f39aa50a54dd740eb3f9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec129c7a815dc3d90face4d08cd3f32fe565538bb1e4fc67c3c4662b958c8119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bb961c5f57867ea839ae717f4b56703b1ddc839f6ed2834a1816d645e3c6ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc56d2eeaf03c4d2f46820f2d312adf7a9f0f2eb00d920bbba478fdce86197c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba85ddebacd109e3eee68b9bc207363f933d69313e6dbc1335aa2ddf6f9ee7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fede86fd8910694af65d0cbc7d5ecafc3e2e8fa4cb0c73f8ead3503447be4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cdfc79f07176168dd8610190446afa4a2341e73fe0a06fc5144b28da6489684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbd1b0afa54d47c8ae602ceed157948ecf9aebc15c03b6991b356837a53cf667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf02acd95f542ec8113fcc2ef1038ca7679de9fdac22edead4661bff3d83bae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56185d189ee9fe0d4e1025e9342bc578e1d17c1805ed518e4c3560e35e09531c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cdee40078154a1e52e7900d1756a5e735fcf32b0c63bc8631762c2e288edcb9`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The placement scan follows the backward L-to-S transitions for byte symbols and writes each start at its upper bucket cursor. It clears the leftmost recorded start only when more than one exists and keeps the corresponding bucket decrement. Six independent rows in this and the other profiles distinguished count, work and bucket mutations. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,852 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b4b0f05bead8b23115b5936d2d3d351825a842f71532aaeaaf728c0056eab294`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
