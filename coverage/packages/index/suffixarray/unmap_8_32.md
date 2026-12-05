# Independent review of `index/suffixarray.unmap_8_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof gives the exact prefix lookup, text-ordered tail mapping, and unchanged intervening and spare cells. The disjoint layout follows from spacing of the classified LMS positions. Replacing the inverse lookup with the original compact ID failed the general proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Byte symbols with signed 32-bit suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `b8740cca18b9068bd1f2fd86466b667eae63a0835492a9409780e1c52dc713e5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89755d5963abb44e3cf494cb348d904d59a8e5c0e4206181ebc0a19eec79a8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8e0b978b1f5d6962d723881b82959c7398677096dfe30835e42d2cbbe77636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599c71251f88c26cf17f9adbb01761d58e82c3efaab1550ae1dcf613864da8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253cd7c9ecf0e20ea52a1a4b392df6d31eceeb99bff7bd2156891eef7f172c6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2ccb7a6bfc9596251f6752968aa8b62d6da28819f8f7dad7d8c51e6c678b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a93d2def03bfd534cc4b0ebecbfb421a3736d9502c25f0492e48a55556496d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d729ad61d470acc7e69af605d95a0184ce76ae51fd7bbcd8e8b0455ff149ddb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81ef8a535cc4457bbb5cef2617e9432e95b2c96a9adc22287f1768e494bb3bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc206d86d1fa7469b96a8688c7d6d89a1415a84642f2eaa87bd5843e3772a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cfc6a4715d932b39a8efe9027c13228bbbd8812467f4260fa8a6f848d241c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1394e0e6b936266aa2f8e3b621686c4780bb69a339146959f000f6cf21586b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2f47a4d6b559aaa52da56659a7e2f6cc08e5a7a730d3fbd9e8e5167ff4b3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26002817726fe3179704e77a8f2c8e4c9bc9b4b4b91a23a16e5160f5d93e59c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `144ef9364e7789fa5fd70c414a89e418c7a2483652b074a476610a6391efbc9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05c794175df6c9f44037dc4494ba2b6a90ee4e82e13ceea7ecacc01de03fc6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d8a0d9fa5bfc6e02c8dc034e38b2fca6c82c4bbbdc5d051b038e25c664798d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c7919c92fd98e8a29323d9398f14ed3f07a52476f1e06ed810738e29df6aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34af1b177ff26b40ff062daa7fe149e54d6e769cb3cc01a84ecf29d49175506c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134f96891850bd3b9be155d9895b298aea80369b3014c7db7e993c20db7436d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329d44da396b6de5bd0e2a3e3713b2aa3285e4d9a57f589f0ff9477e1e546bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0decbc875a7ffd77c8fc2574bfd589feadddd1f0b763614700051c80798c845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb74ed031b51337b1eb9e5de4b295f180a3b2c541d06de0245f7cf5a9d6c354b`.

The pinned implementation writes text-order LMS positions to the physical tail of the logical suffix workspace, then replaces the compact permutation in the prefix. The reviewer checks an empty mapping, the exact single-LMS proof witness and two nonidentity compact permutations with unchanged middle and spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model writes LMS starts in text order into the 32-bit tail view and maps each compact prefix entry through that table, preserving spare cells. Omitting inverse mapping disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6c211f9d85f477c869bdae2180ce00b95de0f32cccf2af2b401de73a7248b369`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
