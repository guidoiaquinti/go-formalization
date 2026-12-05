# Independent review of `index/suffixarray.bucketMax_8_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `c454fb58eefca3f4bca1bc6761ff793dcbc8b1cdce861a6c52c83b6de9aa5ea4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbdc97e9877e8d3097b4459bbc01af3e29fae24cf731579967b28fe59ac75624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7475e230622558a7dc7d50b65c8931e0f4d6f997afc9afbf0768fb305502d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22347d7d12bca35e689d9e06e7f96b2fcb612453d345e68e2e9f97527fe4f972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eacbc9fb7183c1ba391ed405dbcb870dfd9309e21c3f14c72badb317ac8f6940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8fe247b9b3388b2e4c352d27fd322a50163b749d06bd788c4fb6643ad59dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed77f0f6215ea1c9a14cfc257837513e164dc1509d0ae4f02d7bb6682d93f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568ec0ae78c00ed25ca05353a5e621090a4c34853e03de95309f8a33ddb9f402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb9a67a967b6aaca1121b853cceedc6160cb0ebaea6652fabcf0f2953391cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd76070d148dd80a97e96ff89989fb3e85db1f75f5f6d020e4bcf606e6b1418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cdc3475150b4ea9237f2687f596959c9763909d57019aa9f2d4678c7301ee26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0ddaf8fe44f6a397a057b10008ef002b061525a75118f9266e0f6949302bb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabbfd0a7e7ac2ea1e435e42ff0380cd122eef3b79892bef7ff6538686b7e826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd159279333e7a51995381eece0e8f07e42ed5c43208b5841059c85a1c1a9a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c36f24174520aeee4ba6cff0cd467246f746818f4c993bb1788e1905f4fa6e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a054cc2c5cbacbef8ce361454cfaf2877e9e5ac0ede799c789ffa56197e0bfb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7254ac8d92cfe55bb9b4c9682beaa6e7e1ab873888d8f20bcb9c7fa735d17623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d24cad2fbce804cfb8d027b0138bece9d8fe021fadd4ef3314a91dcad1e10f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e206761c96be3187bfa386075acf741a2e9fd8025f99fd2021cb01d35eb2beee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33da7762a84262ac6136a0a9e6f0e91afaf0992577bb97f3175f317cee7e5be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df2f72a40784e26ca8fadf784501ad7594f0d0f092d548b4086426e21e8ca9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3576852d6142e68526266b0d93355f49b3b6e8c0f656b53568516796cfd838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80dcedb9e91b8979f44cc8a43b7599ed793d8740ab9c6392a4339609dab1ed60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2dd43ed7d2bd9641242a34d06898bdcc0b7806fecbcb973ba0d97fb90a06cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0d5aeaa3796019b64342d96fd916d2720ce29162f6d4664f21cec58a08a98d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad189c312e6147cc066bf0c1167675985a3860e4553f3f8b6db3ab37d54387cb`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts, adds each slot to a fixed-width prefix total and writes that total. Signed overflow uses the native counter width. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 64-bit bucket model writes the inclusive prefix sum after selecting the cached or recomputed counts. Byte bucket writes reslice to a 256-cell view and preserve the spare cell beyond it. The cached control fixes the first bucket and its neighbor. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ab096c11516fdde5b62413028751247d04c5fb1a0b441228ac6b5e23a5dae9a9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
