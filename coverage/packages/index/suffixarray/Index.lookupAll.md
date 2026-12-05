# Independent review of `index/suffixarray.Index.lookupAll`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proofs derive both matching boundaries from sorted suffixes, prove that only positions between them match, and return the exact 32-bit or 64-bit backing window. Starting the upper-bound search one offset late failed the general proof.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 65,772 rows using seeds 17, 2718, and 65537. All six independent controls passed. Well-formed complete sorted suffix indices in either representation, zero index, and nil receiver fault or short-circuit. Raw bytes with feasible sizes. Concurrency, corrupted suffix indices and allocator failures are outside scope. The proof derives the matching partition from lexicographically sorted suffix views and proves exact backing windows for both legal representations. Pointer identity is checked natively.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Lookup.lean) · [Comparison](../../../../difftest/index/suffixarray/lookup/check.go)

Evidence SHA-256: `6127a7c7846356838bd702f71946ea255e3c6d44efc5da383591d33e8918e83d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3fe2e80080ea2fae1df943148abcc396d8ec283d717b37cf0f4d77336f47a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f60ee09b9c92267e4718635ebfc1766ea1abe1bb2a281a2f76344d08e9a7a18c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `749ff621a4ece17805c429a5e4ba62a8bd5cde23395ec361da0f8146a5983bd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e645a871c2fe35ba2ea2e4b3a8457face6c57ba2c87f14d51f59990608e741a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc1556ff5c435f4213f8542b9c895933d3d34174c84795fd788ff2f618b06f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab7ce9b15663c95daee23bca0bf2bce219080ece81e7bd543d552e4f3049b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d724012344f3c55b67ec0675ee84cafb6d96c80d8312a59d9b80d94af9844b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c339d4b22faedb98edceea0fda7c818eaf55b195437ac100a9f0f997c8737727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b8b61d1124ecd039131f8fa697467691dff74df20d1d96a5ca2855b69d50be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4738ef266b819625167ac45302d43a19d52a4e2df6006514d2b8948693381f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61483b21f38c833d483fef958e8d3514b65ab38b59284bf67a946ac2a8ef64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2bfbb11a243be5f58d5c865df21da74318036d1a3cfec3ab20b99943d92412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1305efee1333ad8a0c89a9d96bb7ebc81430c03ceb4f17076416eb3d4850789c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec975de137daf175cf0dc29deb59ded199f60a65c81a121dd19e092d7728ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e336e807cbf8c7b37a0c41de1f9bf81347f99c673bd9fb355935ecd876f4f438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c1e43c2efd23f809b6500ea075ffbcf4749e73f786b26f5868636f1ebf0d0ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbfd956a0cb4092510f12a98588b52d7e6da1de8399eea01398387d957c8a3a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f77436a16af93b752a0b95f0e79e0efa0db13ee1743b730430369980b9bf61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577202c51cff5c7a6481120fb49117f1721ca466eced7048660bfb40d0bb7198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b62414aed8f10d65c2029f5bd71db66eb6d8d15709c47688cf2f79e2d42e18bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33d2df8f9ca9bf23c4c1eb72468115bc0b00ec203441c958b29fc6b19da3587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4176dbad204dfb1629ca4b5f001091067f3685e21192037c07a06ba8f98aa130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4df8478938e34eef20890762f5baac164b745fa86b0c6d34149f8c4bfece6d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `479bca5938f7fbeee7dc391f40327ca6a4aaa69bc053513ad3cba22bb2117f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0988282f06b7c37fa1974f71267f4dc6f27ac07d12cba100cd31c3b1d1ae0409`.

I checked the pinned Go 1.27.0 lookup code against the compiled Lean model and exact native overlay. The private method finds the contiguous prefix interval with two binary searches. Its returned view points into the original suffix array and retains spare capacity after the match interval.

I ran `go run ./difftest/index/suffixarray/lookup/review` on darwin/arm64. Six independent literal rows matched pinned Go and compiled Lean. The controls distinguish re-sorting returned positions, clipping the private view capacity, ignoring a positive limit, and dereferencing a nil receiver before the zero-limit guard. The author replay passed 5,772 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/lookup/review/main.go)

The scope covers correctly formed suffix arrays in both internal offset widths, raw bytes and signed limits, plus the nil and zero index cases. Invalid manually corrupted tables are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The two searches find the lexicographic insertion point and the end of contiguous prefix matches. Native and Lean fixtures distinguish a clipped result view and verify the empty-needle range and the no-match insertion position. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,772 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4d471504c004923559b3a25d79aa28c5f3d802a61bdfcfa91398a0ef63c57e59`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
