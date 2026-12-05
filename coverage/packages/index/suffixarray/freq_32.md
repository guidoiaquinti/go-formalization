# Independent review of `index/suffixarray.freq_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the exact histogram of the valid prefix, cached reuse, and retained writes on a bounds failure. Incrementing a bin by two failed the shared histogram proof.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `c622303edc8114d7cab9d10cd1c04f527e6a91db2a5e9460d50fa62d6430d168`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db4fe1007b7ea8de95ecf6d751a8fa0b397f9709ebbb1ab1bfd856d10ea0ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f27bce725d42f7e0a966c57a168accb685bda2b1222796c36c24a5ea180a7df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d641a11dc8fec2be051ad711c2c77630c39184eb12de629396ee2e68a4397d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca63efef30fa2a4f4f93a1773bfa5d5ebed6b1454f4bc9b9602c4841ee278df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0990b7d5bcfee65674a214528e57044cf066a193602da81dc7e8f6d82c26a9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f029376713b8de985239960017c04cd907a2d9eebcffcbdf9a6a5cba691f2680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `befb40850b603a295da7b2be6bebe35b333d237ff5c7c18393bb70ae7d0f6be1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afa9c23daa42c0356557eaae5353036c3d61a81cfe77cf8e4f971bf9cd07fc98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9cbfa623c2a0860a3c012202830dbe0281a2f34bc256ec484747fe7752f52c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05767ca5f966cca6a5bbebb1cf4a66361da8bbbfd65462cedeb4b89db6046547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33035a27d7806db4f2fce9e162366a291f961bd3b2d646b59734efb077e81785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56085f86fba81368bd7f21d6d531086eaa9cee26b767cf5a173c2c7fb3f70e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23756c0a735bf2609ab1922041b724d0eccb70443240d629dbb6a4bf1db2a265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c04de9a6dcce7837aabe63ce61e676223de7c4edd72b3d2a230aea6b84970b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e712cdc5a33d716499dd0a9dc80143267a59c1dfcef051670233a7eb116f0585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ad7eccd2f826ca7f7b9720e4a29af81d822bc31d980b6ad1bcb61dca5bf104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5705c6b3dec718398cf858b6428a0bd0261bcba96a48f44cee4015b656835da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fbe2cc9988934f3b87c14ebff4311649e0d6efd1d2b3a65426aa9d74bd531d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9396597c9eddbee180f520eed031107a0cf316b725e2a9885ac39df3a74d2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d034676271b31a9cbe612f1c091fd7f43dc44861ebce6963ba0cc3b1b5ae8c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cdb76cdb21ff01742d359e4580438416be19f237abea453f3de1cc6c048141c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bb40feab3bdc2bf74e58cf44af30711608ea88678c658535cc11b3ce52b7814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed257e3cd7fed371daeb706e9c685c6a0bb5fb2a12dbefe04355cf90c9c8c163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f125c95ac6ff9f8a447f04a6f354431d63355c15ecedb4892d86307151cc42cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb5b78ee3cde2406c91f068ab4b04e986bc2e1afbd75fd17c13357a304198dd`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper consults the first frequency slot for cache validity. Otherwise it clears and counts into the supplied frequency slice, or aliases the bucket when frequency is nil. Counts before a bounds failure survive. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 32-bit frequency model returns a nonnegative-head cache unchanged and otherwise clears and counts into the original frequency slice or the aliased bucket. The integer control distinguishes nil fallback and preservation of counts completed before a bounds panic. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f2385e7c36a4c34e6dfc341696af0adf9aaa5e224a4d6eaf0f6c2a555faded62`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
