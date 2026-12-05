# Independent review of `index/suffixarray.placeLMS_32`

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

Evidence SHA-256: `1f445ed37528b63d2b18060eda4d5e6a2eb5889e5a9df64091522886560cee3c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c67d2a49698b7da3c07a7e1fefdcb096fba3511bbd97a907eb7fa32785a73c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a89043b07f615a8001a0a8876fb561e043230332a35f4d3c8274c5b7975d7a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01724d25710dabab8ebe50932fe567f9fd5133e8136187cbb5393caa9859be3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `506fef2db3e64e43785bc5256d2e7fc121431f58604a7344da3e2353bd21db91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e63dad6e7b4b9ac3d852d7209c79955bd056cb0137a29498c8ede61ff2d0da12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7e8b952f5a9d149ec5243fe1bf31b5171c64c27ba461259733952e101821625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2066389fa65735ba3257ccfbbede7105ba9ef69f788d28c9bcda4837f3c96b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70d13417513c799feeed1a0063df7454017d1712e5d0c45f4eecd4e955e35d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18eff07edb1167194c997b50add34c0c12c943d16e061f179561429c41574993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f11bed9524cc1d0ac4440cb96d331576bd2d76a880d126c1bf7470b62f35f93`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The placement scan follows the backward L-to-S transitions for int32 symbols and writes each start at its upper bucket cursor. It clears the leftmost recorded start only when more than one exists and keeps the corresponding bucket decrement. Six independent rows in this and the other profiles distinguished count, work and bucket mutations. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,852 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `65abd91159986e742fd3c597a540e3d24cf02f89f6a438385bb40248fe2c24de`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
