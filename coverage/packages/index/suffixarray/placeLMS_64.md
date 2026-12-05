# Independent review of `index/suffixarray.placeLMS_64`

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

Evidence SHA-256: `4935645cd1fad6511f3275f43654dc306dc93eef980a537123ad243b1bb8e072`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4faadb892af9ef079fa37f390c394ff8dfc794de8af14ee4e0162ebf7365efb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609b6d542daed75d868600215d5d08a7ed3822ed3241b8156b56be0dc590ea0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83ca24ee44304d0ef931a2cf7e5ca8c08c53da276ac6548b961bc2b7792961a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec85108b98dbeb95b1887833a3fb00f9d44b3eb3066b368c6162fa62fbfdec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cdc39f63df8fd2795ecb969750a99ee7517b9943ab4793fd9db791261e71752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daddf3fe4dc9b85d498428de7a704cb3c948507729df3c042ab22e3a89ca1b33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5294348b89f3a215a6a5500d44eff777f243623a9c5a482bb14839e92d6ff7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b649661f0353fd2fc28bd61b07dc883e685fe09216f4e050b6225653c566f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8113342f147d0002c0b0e2853cadcf866bf156a69298f58f5574574b5ae14f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `264a3a457dd8523ccc7f73a060cb2ab106d44f91d53699bb3b8b928a4552272b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The placement scan follows the backward L-to-S transitions for int64 symbols and writes each start at its upper bucket cursor. It clears the leftmost recorded start only when more than one exists and keeps the corresponding bucket decrement. Six independent rows in this and the other profiles distinguished count, work and bucket mutations. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,852 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8df8ba87c16f712f131ec3c312d82231c33bfa73cbcf36047ee4ed3de4fe09a9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
