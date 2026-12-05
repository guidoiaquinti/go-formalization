# Independent review of `index/suffixarray.bucketMax_8_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `449bf5c5d2b6068ef28fdfcb10cd447395322f8dce00d0be2173e810042a12b3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8210209f5bcb15a8f05fe9f6e0dce67f34c5e52d4c89fc12953ba5cb5024e743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e48490c559d4f8e47495f7f1bdd5ce36ed7e5a9d140d86c4a79cc2d8961665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69fa81382c8c4a1fccbfdfa1fffbc414c9cd8b23e98dfbc946f824838316643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b964131233dcf31c7f0bdbc7d9dcddf61972161456b3c8be06f4aefa42cb2daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58c6ff3cb60ce29b06e8a08cdf51567e2d8756fb37b1c98b02b3457e1428bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984e4d2b24445c86c2b5eddbd4f4a54ac7fbe83c8c769dbbd7837e2116f3468f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85e39a208b9ba4b931c5e140dc5a331a4ceee875b9f852dd41ab0f908f079d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d817defda8471486f2c296af6480dd75623d55be3a4efd40acdd7d4b26d0157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65471b38aff987a2387a3cd6c92059821d65a91cef98482016df8fb8805be0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56dadc53bb089ed5f1bfa8b58ffbc67a1275948f03d75ea9c5b9db5a722890ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c215fafeb78039a4109b796d83cc1078c0986be718124971e7a1c595ca45c5ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312eee442f98ebdbd7fff64f2dce8c0ed031f0f973530a6a64a60afd55656bcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f35b4aebbf3a8a7a1b6774b7a05a8cfb4f0164796fbdfb2c29acab68b7a96a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee119f64d85d69920b45cf75e7cb5e61024471b0da8b02fc77f88baa4d0c934e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61abac47b842309bd92d8eb0a17bc451759329b609e21716d13efa83a4cafc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9ea7374752fa976d232b0bb0c8a85957db2e784b0e24180dc9044612244d94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c33e657ed783e351b125ae806c6ef6b1da838fbc8f1be67db98eadb9a4b9c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `040d8d82c059185e699498d700f55509d78562b2f33f5c6243b6adc767687cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f872270056d38fd4f75ace7ef59678c1a62d131b49d1426a3b383cc7668a42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890d42878fd8932c756c1dd604773a6a411c9b03df814b570d8f74891eb26a3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f25cf5ac2841f288cd43b2e162f8e212dcebd1834ee4fa115d9b4f8c634d394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a76ace9960f853d98619d578c8799b97d1d043c62e4cece4ee7cf36c530a4a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a7417c89bf6cb1106b785e182486a4fc170d3dd7c378f09f66daf2ff67e46f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c23b1d0917a86e34fd37c0a5a5aee68cd287af7ce487cc7d1b3dbb6300605f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f612b9f05b54e1517920517250875dfc56ff30af714456490dcf3983f59b51`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts, adds each slot to a fixed-width prefix total and writes that total. Signed overflow uses the native counter width. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 32-bit bucket model writes the inclusive prefix sum after selecting the cached or recomputed counts. Byte bucket writes reslice to a 256-cell view and preserve the spare cell beyond it. The cached control fixes the first bucket and its neighbor. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `963a023673b96175bc34125c6dee9a0b4aed351342f371f095f05e1e32c2c904`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
