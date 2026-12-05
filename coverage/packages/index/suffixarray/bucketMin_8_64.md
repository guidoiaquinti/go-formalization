# Independent review of `index/suffixarray.bucketMin_8_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `75417d7c65529737e9aa3809d1ba779306d99d91a6c57fe50c2537c272b83de2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2284ec0c80e0b7062aa915572103587ec65f422c991c01205bbc7f4a0696942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df86d2d069f96136b0a82f8cd9c8dac98cb36eb2bd1f7070f42d6825c07b527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d6a10f0c0ad6f69b769a31f3e81a231dc888226ae7cf56178cfefa3306ab31c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00eab0c7ea0ab34ccfe9aa6a6b98eb372e099ba13c208b9d6289d97406b01395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7051fda9d06be627d3d877747e1abddab4a02647784b540ac9180bf52e1af5ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1e1da1b072a43abd5d2b93c882305e5b0827f193a9a7dd09fbd6d0aca98e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715289102c9606888c5f5ebd78bd63b4fbb9faf4ab36172d85046d8840af2072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04f388260e8e9b4d5a99944274e566eab93b34ec0e777691b83d0ab07224af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8789d9d74abfe3ad8e37560abd54e297802dae9933132b3373eed168413f2d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d71cf7aad2cf7ca6f86af5d665159ea564b5b7eb80204fa71aac36295243bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b158532ef5f08f8d76d599ed195bb29c7e860a240ca75b75998f4b4d5d1bb0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3179c2dca4a0d606695e114cc251f01e6cbbda8d324ea4419e4640cce87a8df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dbfa5d7d5f8156c92fb9f85e0cb77d1ad09ae7fcd001420368fc4e319a31099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2240933cd69851a3672e553691e70729c9bccd771e507aff9b460203dec1f503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8cf8332919825c8888e034562e54c9d7ae69c65a641b21363bd52f8c7fa10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251e9eca9ae3cdc76d2e2dfc5e222f004f9cf73bce53dac1a2e9c63630283a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abbae9c6afdf6767e3c036fa96c1666fee3ceda23e3e6b0730d8b772af8423bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751d59c1946951dcb4a821e8bf8f0703a8f6c34d8bfdf24fd3a21b5f47e05c76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90b7c842cca56156de3d0ce798090521b243b161bbcb19a7d6e0e338544bd0ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d9db1f8e949ae16a0f1b2f6f0a8dfb2ba2b9bfb1ab8603e757d5ed15ece135d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b4b03d2f54ecb43f65ff4fd17d376033bf9e1d806fb40161c139dab9ce732c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `864dbc97dafea412ab01e42cc514af4e8b8ba107a71a077226a77ab597f96859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c7305abcf0a9784edac4a0434c253e8ac3338ba3cf2fc04108761fc416a832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f19315ed531f6112e3dac92ecec2b2cbfc0040456c88edf52e2ca7b32e1efda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0643f8db305e855526427e3c131e295a0976a96145ec36c2bd6ae3be86eeb4ca`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts and writes the prefix total before adding each slot. In the nil-frequency path it advances in order while the source aliases the destination. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 64-bit bucket model writes the exclusive prefix sum after selecting the cached or recomputed counts. Byte bucket writes reslice to a 256-cell view and preserve the spare cell beyond it. The cached control fixes the first bucket and its neighbor. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `5971fa7c0423128f675e2d3679747807af7416465b32a2e0780811e41d75a363`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
