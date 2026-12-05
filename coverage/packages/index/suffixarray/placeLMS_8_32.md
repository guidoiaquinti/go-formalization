# Independent review of `index/suffixarray.placeLMS_8_32`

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

Evidence SHA-256: `2d0b47109af9c7eaec47c8522ff481219b6555a57733c9812f875ad000e5d10b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7f64aa460d3add1148c7beba531c5e89ed1bad90c1c0c063280663f4593b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48da6a5c62e25ed033bf22932e7aba3184bde911c25c3e4ca7dc9892bf11207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c969386ae9af6f40d109f33a20609acce622f0fe1c784481fbad05e8b95dcc3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ce3821484bc6719f809c0017c965824b2992326a0c19f337e13eed36888ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7990096d1eb1989020ee7b2d55f3dac498bf04c572cbb146e3fe112155a7e519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42eef42292de89f9ed1a40a345e5a87041f2e4be4944c2621458138b203ab375`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cac74d54519ca1e520f433caf6b75b1031fa27bdd67bad61f03e56bd8f10e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239627bdfeecd031117f1840e82c5d27a13e069e71c6d5bbddd78bf48630a6c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb2e1341e9515eedbf7c6fe25005dd8ad4833e53c4cc0a3c20d8d3e226fa44e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4b601042dfb2bb155a993f08851c74cb1222efbccf893d771f12961f3b0ba2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The placement scan follows the backward L-to-S transitions for byte symbols and writes each start at its upper bucket cursor. It clears the leftmost recorded start only when more than one exists and keeps the corresponding bucket decrement. Six independent rows in this and the other profiles distinguished count, work and bucket mutations. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,852 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a125ddd262e95dbbfe55cac7f26651f8f3be5650dc28ee219ffbccc440e80797`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
