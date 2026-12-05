# Independent review of `index/suffixarray.bucketMin_8_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `8671135102e09c4c0c06785d52e2a5c78b8607b8e24e068bb504446ed50d5ac3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff6f94313353bde3b20fc0c9bbc788daa78ada14fc4c7b42dc0781f1d87b3868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086f13a4fad0805ea916e65e120b0d4eb1f0ecf6908d51ddec515d5dfdeb8916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cdddf4e5f521b43b75330ffe59daaf197a99b36a13a54cbdf01aa203c44de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e3c9c024ea1195455041f0b18bb37a1a227e3d8b064d0ebe4ce4a86acbf05a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34a4cf2defc118a58d67e9904b8396b9360203bc7c87390bcb630721e9a6b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f247284204f5957d97c038d109f7cfde436e73284528a0b14ce856680e8528b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb464f9a17660312c83ce790a0a9469218d06e44e5d1a62747a8a9f69cf65f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed0d0037f074f98594fbe487d8ca2e9b24023cbb2887ce5d9a4d50e3d5819ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee2c884b7ccae3d4849fd09eeb9190c2a723e865d9b188450d9bfa33a0a0e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d1f9b1bc6d3bff5324cd51d18d86117b5c0da2959f3813c7a9c2d9753d3be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4da321afc20113770ef6b053777ec82e88cfd128fc7c4cdb68c4f4fca715dd73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b510d59102b673022e94d58e93337836f19c83890c191750f11023745a0d2986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1d0dafcf96d9079bb8fa96dbbb27f50c7d33b7b22ec06de39a5a6862c6e90a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb148d0448f420acdf2183be54cdf6c1ba69052b5a0a9f102945ecb255b73752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12e3e12530674dbadca091e24dc16de0ab39bd0e8639098c1e6cb3227a6801d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef26b7eb559898fd585fc35d9b17198b498a77dbff175186e9252bbf239f016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f68181ab133a0c2454d2e11843dc1aac025a8d7ca920a544fcb5d086223099d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48122c866bef036bd9ff220097175b33f67201615ca603eb55badcc5a75ab734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda10a2c4965c73bf85f57b974e0cd7a9460cee489f112a4ea6f8a2f60abc088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630a20c81f44e9b1e17dd702b5d09d0319e1cea26f1b002db00f3829787e1563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d76cb033c6634e099507a93808e43ca20b6268bf3fa4f4b4a586b48bc8e10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e05b4a93b9460181529694c3f37312192a1c24ef50c5d49070a82ec9c91c8a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f727f37781f758276355b392a77f347eb93793e45075eb307a346e6393110a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9991797c4e1bf0f3af80c9e8e260ec9388f88dbec9aaa2700920aa40c888e994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac12b4ced231ac12302ccf716a0102515b07b117c36eaaa66bcf17dbf1efbc5a`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts and writes the prefix total before adding each slot. In the nil-frequency path it advances in order while the source aliases the destination. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 32-bit bucket model writes the exclusive prefix sum after selecting the cached or recomputed counts. Byte bucket writes reslice to a 256-cell view and preserve the spare cell beyond it. The cached control fixes the first bucket and its neighbor. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `c52e4f36e5c72fa2fd0321420dcc1cc1a9a6bc91261c9c3a7b8b32870b79baac`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
