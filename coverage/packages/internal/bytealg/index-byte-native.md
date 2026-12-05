# Independent review of `internal/bytealg.IndexByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/ByteIndex.lean) · [Comparison](../../../../difftest/internal/bytealg/byte-index/check.go)

Evidence SHA-256: `98edca8cee3e05f6eefc3a63b44f24b2b185348060e57abcb0d16e4a0839516f`

## Independent review, 2026-11-28

The pinned arm64 slice entry passes the search byte to the shared string implementation. That implementation derives a first-match position from its syndrome, masks bytes outside the supplied window, and returns -1 if absent. Lean abstracts the native vector operations and proves that the reported position matches and all earlier positions differ, or that no byte matches. The direct native slice comparison checks 3,587 boundary and 60,000 sampled inputs, including nil, empty, raw malformed bytes and varied alignments. The shared controls reject reversing first and last on five fixtures and conflating no match with an index on four.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `c4fe7b092bdb6e36a7dc6711db85f26c4fb9de76a4b7417808e9f4d465a0c0e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9e9abfb02d3abe479f2aca651ef111aa576c18b420e2f6c32bbc93fd7d7ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82e7bdf3298facb34f73c0c1b74f5efb18442f3289ac89fab9523ec768cb942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d9ade76a3527dd3d62d59cd1c58ff044bcda37c266656b06878276c7a6d238d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe3b410d7f275e9de53e68741cd08fab7b505daf89b264e8b0a094180139790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a025d2aface8b7503ce8b93691555f390cbd7e229be8fd424c5f3534b6cb0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed3610631cc259f299414be19cc8712dff747067cdc64b746bf7ee9dcc8a628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203ff6ad05e3bd88c3d3018e8aeecf6c1b71e194579fe09674c23a5982686166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fddd9e155aebd01737edb8f3d50064712146d20480cb5ea811398019507cadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d85715506fa54ca516fb6a62a57faa688f5e4ade84d38b16ff385658aaa37d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72e4e7e86afe3655f8ca617d7ca71b25140ee2b90108fac930897081721282f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8607192cc91800cff8d45ac319872b3fa09c8f0624499cb9054768dce7965f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a6f3646f76284acb7cb525838d904328fc7800b8f3b0e5523a2638b7bc2715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ad4ebc39539a02214fe64e7906158ee03809d418c2d936b24950dfec3cc520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8f00139db32c020841166c5bd5205383f93db28ef1a09a4721188e0ecfbc26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bdd55690154c4b02cba64feac53e795c4f0743d86eb5f6902b06a623769dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab47d4fe8af0ab3e69b0bd310ac0d9f606645e4216fbac1e2b08a981c4ea99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a8817ceabeb4ef4f13d05a04e4f1af320204667467e079c1462c50688bf696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7905621a71439598a459a5c20215176b9c9b84b0d75ab069b4d5aab06b95f25c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2443272e7e5ef4a7ffb5bc563a506cc519b74b617a05a40e0e631b71eb8df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78d2838865837082ca30d7033a7d2d0a4e8a093065f19119fd1de26e351174a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc85235befc048f45e60bf521772a04ef338b404e6d35e72fefd19fcf81c11f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1914e24b19a82f2802a600696ef56d20da0132e63de9cb053f7e7367675d4ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77642e13ccba6ef97b73752da76f1fc00627fff5327b7688aef7614124c1c6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67fc1b3e78e9688e2414a3faec8fb2953e7cb196ce830d3f5de5c5be89b52a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aee35e7039668fa5ad6d4b873080e574f4d2df0dd21d61ff6e0f073a1e611e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9203387645ca726c391cfcec59fe43f6060bcf567fde27a8549d0b0ef917b98a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc2b4c5afc44d805711310d405bf5f24599568472fe928fae7486a05d88aa45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1cefe846ea0f4c9297396867d72039b99d633ffb84f9a19347be5e874a3811a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cbeb96a1bc3e404eb9bee85946faacf1837224166beffea76c5a22991342a21`.

Go 1.27.0 returns the first matching byte offset within the supplied slice, or minus one if absent. I inspected the native declaration and arm64 entry in indexbyte_arm64.s. The compiled darwin/arm64 overlay contains a direct call to that assembly symbol. The Lean result is characterized by a valid matching index and the absence of an earlier or later match as appropriate. The missing theorem is equivalent to target exclusion from the entire list.

The author comparison covered 3,587 boundaries and 60,000 samples using seeds 17, 2718 and 65537. The shared independent control passed ten literal cases against the pinned native declaration and Lean. It checks nil and nonnil empty slices, empty strings, repeated bytes, embedded NUL, malformed UTF-8, offsets inside valid UTF-8, misaligned bounded views with adjacent sentinel bytes, and vector boundaries through 257 bytes. Returning the opposite matching index would fail five cases. Returning zero on absence would fail four.

The claim covers the returned offset and absence. Instruction layout and native execution on other architectures remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
