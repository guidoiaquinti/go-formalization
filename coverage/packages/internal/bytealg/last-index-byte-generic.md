# Independent review of `internal/bytealg.LastIndexByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/ByteIndex.lean) · [Comparison](../../../../difftest/internal/bytealg/byte-index/check.go)

Evidence SHA-256: `53c040fb7ab305bb48bda2c57ea6ba9c89f4b8b6a9adf4659640d637e1f30fca`

## Independent review, 2026-11-28

Go's generic definition indexes downward from the final slice position, returns at the first equality encountered, and yields -1 otherwise. The Lean theorem fixes the maximum qualifying index and the absent case. Go and Lean matched the positional oracle on 3,587 boundaries and 60,000 samples. Using the opposite end fails five controls and replacing no match fails four.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `0c614c0329ff0d9f850d9b5b972ff10d60e58ef7f01e1832369230665c05c66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8edba80a2b9e82a9317342f386a951f541051bc2641b5a1df679859c6f10e302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d242516efb14692b854ab9b27091bb7ec64e0d230021fb6799696716528657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d1bdae5c778d80c6b9dcf3e77941a892df74bdb7ef11aec12ba1a86bf180905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74dc114b5f443ae9b581ff4f5a3ffc215d3d5ee33d711ef6a951a5a342ac38a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf3c0ddb8f2e898eef834fe29cbc9e69a74741b15c5df156faa28ce98cdec48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a0206bf4376eb6a40d1090754d67e08486af9f92f233399028a954e1fc5778c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e79db5d8a4edd1061c994ecaf3c17486d9505dffc2601235af269ed608e151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28fdcc9a69e89dcacb91d8f1782fe863126a6c363fa8ff6d50363b3d52999a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b1788540f81fcd4b8a2244622c4413085a46dc02a3f76f2493adad4828aec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f6e5c23dc5a7f87d77d8a154b7557a62cad611f2aa9cf91aaaa396bf202557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5810df4a87ee11295d3aad1f47ddb7c9b1b3100bb914c9386988c381899df77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1e335804915b7141a9c41a9d29fb942847a8d25f9f862cb6831c7d4b59b465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3324b89f0cfeb88d9d2440bbc22074f14b2a00c8198530d2c11e6b284191e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c41ea6eccc553456dd7857859057b5001d2824c36990ef4cd9473f4b861c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c8f42775ce3e768798f10aebc6aea94f9a5889a4b972144567e9a3f4d28a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5733548a37c0c69f5a3a62f1b9c283e46f8470ee4249717483799a08ec989cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60e175aae955541992e983f2554801db990b70617d3ec4a23563f491d119867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d2f33506ebae51733f5f8b7b722172b10196ae2f3e01f35a9b7b28048432f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7b0d1da2db72cda73f39b286b2b4c8f1fd261b3cace90184db529af5ce6015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7362e6d2df089dec0646220f88daaba635fb253d9a38cb5ba9d173b06ffa6d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd91b6d9fe1d24086d3247b37e11526fb89908ac003fd9e60cf150544cdbe49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `422fb0eb2cd90ef4442b6f9b774bcae19521319be1eb52f1afe8d6ffda656d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ff40a7acee120eb879646088989cdd7e799267a657c91e5207883d098c1689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8707861b299544dbc098a625445e67536e0b0549d0e2be7a2139255083d4b80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16f388568cd5242ebdc31d658000e220ac9cc7dfd8f781f912ee34b52f6fd9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6c0f9d30b950dd2a3db2c5b79e7b74ea7b6df8774baf58dee9bb1fe33b7b4e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e82103b87a74a77234f7f7c1acc3f6651b4e71500317b92657707999706355c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2405563b09212738315cebad2141baf007603717fea11b5245ae8db6e04b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50253168b288ea59cb5b4655e2779996c4af3b9c6a3158d8241a7f8731343b79`.

Go 1.27.0 returns the last matching byte offset within the supplied slice, or minus one if absent. The Go body in lastindexbyte_generic.go scans from len(s)-1 downward and uses the first match in that order. The Lean result is characterized by a valid matching index and the absence of an earlier or later match as appropriate. The missing theorem is equivalent to target exclusion from the entire list.

The author comparison covered 3,587 boundaries and 60,000 samples using seeds 17, 2718 and 65537. The shared independent control passed ten literal cases against the pinned native declaration and Lean. It checks nil and nonnil empty slices, empty strings, repeated bytes, embedded NUL, malformed UTF-8, offsets inside valid UTF-8, misaligned bounded views with adjacent sentinel bytes, and vector boundaries through 257 bytes. Returning the opposite matching index would fail five cases. Returning zero on absence would fail four.

The claim covers the returned offset and absence. Instruction layout and native execution on other architectures remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
