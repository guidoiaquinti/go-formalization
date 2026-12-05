# Independent review of `internal/bytealg.IndexByteString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/ByteIndex.lean) · [Comparison](../../../../difftest/internal/bytealg/byte-index/check.go)

Evidence SHA-256: `2b27d67f62d84a239d7677f58d530ab33427c80a1010687eb07d4ac8f7351887`

## Independent review, 2026-11-28

The arm64 string entry treats the input as raw bytes, finds the first match in its masked lane syndrome and maps absence to -1. Lean proves the equivalent first-position and absence outcomes over all byte lists. The overlay calls the string entry directly on 3,587 boundaries and 60,000 samples. Sharing the last-match result fails five control fixtures and replacing no match fails four.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `769197888fdf2ccc93b35af01abe5cce69a64febdb49883125dfe8b9ebad52d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `492eb6f3fbeddb0d3758694b089a7a7b55f50a41852a58065f81219071b087b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1d6d9e5d4a85096f17acd76eadf3d7b92d641221df36762735e031fdcac70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd195b3aa3462f9e87204df0cb7676ab6c809d71e695d180bb0f45f2ba66ee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527a240078a5928ec42a58d46da8ae335a9d594bfd178b29d8a1dc4b2cc413c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11065331fef3ad4c6a0bbdf42da8266ff5dacd9994bcfe0c75ce13c807631c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c647dfc75b8188c24ee75d09534de34d4ce5397c759f5811be57b7d3c5d93a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d0c56f1e92592c9a76acf9f5c10fc408cbbbc59033f45b0a9eaee7ee0a916e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf51215db391741df22107d91533ced71b03d8114157ccb8f7bfa91fb722699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898dab7897afa0b2e5b2201f3cb2a6cd80c36b4a214d471c157dfaf17d06eee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc148e8ac965fb6e80c3f428a8dd2619cd6caeab4c1e3a0e7f604b774c65e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `440e010a3e362c2644b3b546a069a5067b2b6de5028c7e569f0643584ca41284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0caabe61bf38ad716ea22dde85b83bc8cc4542a1f38ab159fca0a27a4d376cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1576c241aa5a89e57f7c148e6488ff892bc58b51b96a8fe8dd6d256c953f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5d08e0b5adb53e11cd945342509d937f34fac940ef580976692c21683decc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3723dfb659e7a7f663266567318d6d92bc4f743da8b65b92455dd3c5877e911f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c532bf20eafb36ec358339674b710f3602dd36a1acf644cfbdb9ef48a4d91b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839b29fbba8a716fd6d1a6292ccec72bcd732ad6e798a2787a92b29079186b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0caf88e7cf08b8ce63e69bdb2fe5679b1f75e3aec65370d8748cdf386e8f77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce14fe9415b11f4850e6e14a6f558b74e7152927fbce25c40f36cf0e7b7c9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c124e96101cd7884ef0860870475c8d8430b851e9bc266959e5ebe90213b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f03c478e4df54678301d92e858177e908cbf89410a39f2bc098b9a3192a00f5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbe25b261d52907a03a2ecefe81bd3680c71b43c850fc0af03eb79773cefcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fee49446476cc1f917404580f73bfa9416eea346ad92baf915bcab8bfb0971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6224726236a1c315ec764d1b711bff9d541197c5240d67c9851a4d72073921f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdbc5db64bcf1c09da1acde1e9debb19e874b0808dcfc8df656eab88b4fbe37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5c0915a1f57d4c1ed80897e865418d71cb1b6f38b8c68532c2ffe772ce30bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7329f718b373de02bfdce4e67d06ec0d79b9272827c91c42b35a61fd95dd3ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92be87d24150bd98bd07ecd04bef036d502db465090317dffe0831e5788c9d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f95e9b0b57708b8887c8ddc4e96c57ccb9f218c2e4ff6c4c5489d684678574`.

Go 1.27.0 returns the first matching byte offset within the supplied string, or minus one if absent. I inspected the native declaration and arm64 entry in indexbyte_arm64.s. The compiled darwin/arm64 overlay contains a direct call to that assembly symbol. The reported index counts bytes even inside UTF-8 sequences. The Lean result is characterized by a valid matching index and the absence of an earlier or later match as appropriate. The missing theorem is equivalent to target exclusion from the entire list.

The author comparison covered 3,587 boundaries and 60,000 samples using seeds 17, 2718 and 65537. The shared independent control passed ten literal cases against the pinned native declaration and Lean. It checks nil and nonnil empty slices, empty strings, repeated bytes, embedded NUL, malformed UTF-8, offsets inside valid UTF-8, misaligned bounded views with adjacent sentinel bytes, and vector boundaries through 257 bytes. Returning the opposite matching index would fail five cases. Returning zero on absence would fail four.

The claim covers the returned offset and absence. Instruction layout and native execution on other architectures remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
