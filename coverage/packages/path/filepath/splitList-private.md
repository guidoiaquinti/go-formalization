# Independent review of `path/filepath.splitList`

**Verdict: FAITHFUL**

## Current revalidation

The private profile rules preserve empty fields, split quote-aware Windows fields and remove their literal quote bytes. Native Unix also checks empty-result nilness. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `714a1f6c48aca0c5589b2e84c42de1749e209ddbc01f659f03ed4d03d40d8347`

Previous evidence digest `89ad25aa410c62f3e103fda03e270f720bfe8b42e7bef8428aa7576d01952f38`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8dc5d8dc959537467c642764680b1df4f2f1a06a1db9c9aa19952934035d6645`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `82df130720dfeff0da23fea6e0d1c3f2c8b1592b80397c09d57774b64f69d6cf`.

## Independent review, 2026-11-28

The private implementation preserves nonnil empty output, splits raw colon or NUL delimiters on Unix or Plan 9, and uses quote parity to separate Windows fields before removing each quote. The Lean fold preserves field order, empty fields and raw non-quote bytes. The differential checked 524 boundaries and 60,000 samples. The strengthened control passed seven direct native and three-profile Lean fixtures. Ignoring quote state failed four Windows fixtures, and replacing the Plan 9 separator with colon failed two.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `97d519728def6d24a99b1feebf0b6b50e307f703850f1c54b9d81019965571b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0a23a321bd816b03d4d98ce4241935ea2d67a2d1966a755638b8102d17a265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d30dfeb6518ee6b718b4e6490275d968c99cb78cac99bf44d56a71834a92dcec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30616eda6165954763f3011a33ee09ad0b3446f579f59472ecce5ddb41bf951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9bfda68fbc5e017daed2b0932b01cf950d86753591463614e76b5785b5aa7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a20102ba1d0c048ef04084e278b77da4a4e0f1999257937609eb7514999b0b33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d128d2169fbcb4cb5ed7fd3d891e9f23e7ba9458fdb9ff96963c345f30e63a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `233ac015034b23175f89b3ebc8aab9b6f7d5fcdee131dc5e07ccf4c35652113b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca3ec3274f54b89e356f14f3173267853700405d6aaf94f1c98984c871de83af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9b31b8efcd14c7f12fd9eba2c0ab32aff89876cebddbf8d302b7ca46be28acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a724c6aa54d396cdc92535ef47cd7b2f8e403c870766bdd5999170eee868c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92827dd9312d52a295a18c421f1f118bc41afffe7ab154c5113d6536eb3aa4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7622c5b568f95ace8cb91a0f56ac7e92e39aaa9135f9c7da1e3f3fa972439841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3e493a57bf0eb4c56322d6dbbbcd14c92dd84d2e3b566d65304eb772220896`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02265fb9f5c3255ec113f3f7d0b7eaa9afc8cc36570a506de2456f609c531d94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0a079d0b7af4ae2399937cbe33665389108dbf9d9106b11e858c10efc917f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f5e8a1e7b4c0e1d71f3ce8fc54ee605ed6f22d9dda59a4c086a172d6a7da56d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb08efaa9f613ba00d39c2b82a0c7faa10e4e4a98f7b3cb3d42ecf80029001aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25670cee4d969801652752f8c236381d196fb6d2be7a47e66eef4590d7197f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81eebb34f4136a125129bebddc400615fcb3b77fe4134037b6cd257c937e56f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69768b12100ad3b1d38e4ae6dd471a923bc1034671a2253494dfa74bc83b1713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42cee7e13e8359aacfdf898344e12ac60b500cc249b3e9b8f1711a43706ccee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23766f74fa252bb991c68b2684e1aad27e11275792a1ed00cfac66eedcc611e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `065ccaf4e886c73fd57de430688b52613be4f49da1f36a9d56bdca0d9be6368f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e85bf7de8c2575f37865454029df3d39f56731b7a4761ec0a695a1dcc8ab507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ce243df5753985ba9c17288761d83f0c009cd90734580c424510264e6dd5917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30eb22403fa81c7973c1613b9b9e574cf378ed6a8950e0e0f8e8337e3ad9dd7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a85a278f5ab0f25362cdd074e50c9fd5e7343833f41773ced59b018c2f3498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e7121adec46b12f6d4208ee0fc143a63991c5301f749c3070bd08369b3dddc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `badc81da2e48e6cbf7f08d039ded47be9b5193863ddaa8e5b64f05f6ab188126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ca3c5290f7c6c17501de95a0f10953f0217e81e1452d5f3ecaeabfa2d59432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99491448d2cf10e9f47762d19f673643ab896043cccdada65b3b8f03bb79da96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b44ea4873b6bbbc771325a8c78aaf93fe15565f8f6c508da314d10e3fb5740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2164a8d8caa4fb842de3fc1c9ef874d9b6f46eb1e5f68f6790e9d959e188bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f392c78a123118d190e1563fc1732f4fab40ad62416230a7ca9823e8834e381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bb7de25ce3200c6535eafc9982d2afe21c0ef8749e5d3ec23bfdb6bcab6be72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3519403e1d979052e48de647a6afb5e800d262f44e244646c51e37dee8972a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `500f343f38c6d1dd76ec6c2852de290df1328672e5d6e6f10e86f3d7359f7bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f17ef239133bc2e1878d9e56dc6a3f091af7965020d6846461545d7ee297fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ada6acb045bc0466c56ced2b743498133a235c4debb8335831e45379bb461a`.

I compared the model with Go 1.27.0's private `splitList` bodies. Unix splits on colon and Plan 9 on NUL. Windows toggles quote state at every double quote, splits on semicolons outside quoted spans, and removes the quotes. An unmatched quote keeps the final span together, and a backslash is retained as data. The Lean fold emits the same fields directly and preserves malformed UTF-8 bytes. Empty input takes the dedicated zero-field branch, and the native overlay checks that the result is a nonnil empty slice.

The author comparison passed 524 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. Seven additional literal fixtures passed the private native overlay on darwin/arm64 and all three Lean profiles. The fixtures distinguish adjacent quote toggles, unmatched final quotes, trailing separators, part boundaries at NUL and colon, and malformed UTF-8 from a literal replacement character.

Native Windows and Plan 9 execution and backing allocation remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
