# Independent review of `index/suffixarray.bucketMin_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `cc016de6200dac5f1214c43fff3134d73be0de6838cacb25c8bada28233e68ff`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5c3963b4d769c038c7d87856c7316de49b355e9c8f7df23491f27d823e32be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a467d7c288b1a38abfb391297ade1a143c19dd4992d91b6e0b27bcdcf7628a07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2709dd01bc1643fabb67a99f5456e5cd5a5661f96c46e65825be7d3b87345432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d53579770ad7ab042b9b10ff96695a5cf5c5fef7f94176bc4388c19353690e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c802bef4937bad1be7fdd1a0d0e34d614b90a0987e2359c53f56ef7882c0eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41aa79d63123413bec967c1676b3471317ca72374a336bedc73cd371d32d73b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68569307622cc6094422fc3528c8e3eee0fa059abf0fd8614b60a894cf2d1c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92fe3d264e79c4b13db7085fe0f414ddf1468452ed7a9c6af50c328776b557de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcbe3ee61b7cbc80db8c32466236e0c9bc2a975ad5663525a90e134763edf5ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a5edbd0687fea6d94bcb87836b4df222c1453cbd5417106b8d367fb3f69aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4409466d304ac6cb4b9d3d6c1ae4822a14071fff127d966579387b0b77bfa0a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8cb9026949f1c855e7c6df8d62e802d328374e7dd05b70b2aab83efaa8142a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d8058a78a1db7c33282d589b2a2af7c53296448e2c288fe1547cc28ec955cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `623b06e56134d450d2f8aa1412ef1f4646f431f1a112fc90e029faeb8d5557bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e244051422ec7d8a558a67d791689b1ad2a54c7968640eddda8bbfb935fd4f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12a80cf4e18c0dda9c70eeceaba98becd15d4c08502a9d604f31fcd01ab3b01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a36e92edf9f9265df047b618fdf68a5c9cbddaac860b3d34eb970ae3e239da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af69bc6c8db5704fe918709984597f14ebb0d48304a32ce05cdbab0a776dc510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6102af0c88ccd4d7ddf756d6d2f96926d96b1cdb053550d443400484ea35e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72ea2aab47954eda3ccd86ddafc94611e29f023198f637912a6301b49a60fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc1f5a51323e98ac19a4474e627b2130e835313fbb22ed4655741eb02b7fe1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b148563a14a1ffb97b343943a86709e6cb7496006c059c34331f979fa000c62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4a1b57a0e0d4c54d63c64b34fcce9603537058f38da833ca0eb4a73978f338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26ca7cff0edcc10b41d4d5621d2d43ae6137453dfa162334779089710ef88b7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488b6d25b1cac731231a8bb19229b74784196484370cd6f6278c6daad9ee9427`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts and writes the prefix total before adding each slot. In the nil-frequency path it advances in order while the source aliases the destination. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 32-bit bucket model writes the exclusive prefix sum after selecting the cached or recomputed counts. The review exercises the nil-frequency alias case and native fixed-width prefix arithmetic, including boundaries at the largest positive counter. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `994bd07b23dd4b71c4abc119fbe522ef496c15bdde953882ab9ade147f8e42e3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
