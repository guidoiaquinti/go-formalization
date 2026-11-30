# Independent review of `math/big.Int.SetBits`

**Verdict: FAITHFUL**

Evidence SHA-256: `a5c92d767f5f088321e677783c990a3d74a6f534d9af23c111d18183c36afa95`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f6075f8affbddf5477e6d190e0f070d76c180c93c76ac434120542e655080aa`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca894138bbeb04966054e729dfce7f6898bc61c504819c80b35cebb3e5939f92`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `43fdbb51f19a4a3efd6ee9626b40c194c608525da94c6a49bf59a75ecb2971e8`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbc83b2e3800c68026663cddd915e57355c6e36405c0004876b9849fe00bcbf1`.

I independently replayed 768 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `2816db35911db195ed1b5d1929a31fdc5328898477460e48df9b27acdd3a5cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19ac1b7c9c7a41131597379d1a53537b35f14c3d32e1993c42ddcc145e7a4880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281510c4565c17b45de61329ff43421179467ec3ea413502ca5b6dcf409a044c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a663de389ceb1d9f40108d1c4b8999c1aafed5bf5cf052e9475fd94677beee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5aec62831ed3825a3d741ede38f7fd702458bc04c990f8433735c056f441d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112bb89303ebef8511744e4d4aadc1c05a6d70131c49d43586da6d4c63053858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c5f69cf843bf626d9641cd66f30f5d74b936be3c7a16d413cc0148b82676fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a3aa1885cbb70729b3a24111d19a6cea4f37467a2251c08cb44a20d49ea4afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c6a5c9044be773e25aa6cb8f89f5fbdda1d7e8f7abb0e855a4841f63ecf576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd3ef264fee726ccb86566c7a8494ae921901ac83b070a39170554db938ab025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e0553b35725d09e424653398f5c54b40418458571226865bfda6359c42cd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285f8e7c91f963de37a173ac8113eb1da8b9392ad40d1b926729cfca7724ed7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67733de9b8f62912764591abd792ecc76e9c0f10c343fa1acde57caab4230b55`.

Sets a nonnegative magnitude from little-endian words after removing high zeros, preserving the normalized view of the supplied backing. I checked word normalization and retention of original backing for Bits and SetBits, unsigned receiver assignment for SetBytes, and big-endian absolute value encoding. FillBytes clears and writes from the low end of the magnitude before reporting a short buffer, retaining the low-order bytes that fit.

Pinned Go 1.27.0 and compiled Lean agree on 768 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise little-endian word order across a native word boundary, high zero words, a leading zero byte, retained low byte on a short buffer, fixed-width zero extension, and a nil zero destination. The reviewer checks reject a changed result for each declaration. The review covers ordinary bounded magnitude conversions, identity, and short-buffer behavior. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-magnitude/review
```

Evidence SHA-256: `Evidence SHA-256: `5acd8d02c37b8eb7b0e09ba601e1ceeaace82d9581e985a82d9f874927d1b8f9``
