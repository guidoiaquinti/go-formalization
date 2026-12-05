# Independent review of `internal/bytealg.Index`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Index.lean) · [Comparison](../../../../difftest/internal/bytealg/index/check.go)

Evidence SHA-256: `4c1856e938c1fa748c9cbc7b97237c2ebe173de6b043e3834b962e996194568b`

## Independent review, 2026-11-28

On arm64, the slice entry marshals both windows to the string search and the implementation scans candidate windows up to the final legal start. The Lean theorem specifies the first exact window rather than machine instructions. The oracle compares the exact index directly, with 7,936 native 2–32-byte-needle boundaries and 60,000 samples. Native amd64 execution remains open on this host. The controls reject reverse search (two), omitting the final window (three), and scanning beyond the legal starts (two).

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `ff707f664b52cac32c0d7fc43eb11799dcbf0ac4a84fc7423b7bcea83449ed4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f7b44a6941ff5eebfd9b882254671e0953c07430be80166ed31bb657be5434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200af8a36b1d0b27cbc231c059479075ce04afa37478c217b45167af5a9df356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27737f615ea6cb3df87641079f27346bed5a63c223e710f5d4bc8e49274d984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148c49456c968888dab4763202bfbf31eed5cda42409a8ba63fb5d3f65e39346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b817ea6c3a187dfa3c1ea487bd0383aeca47805ff5aa4c2dfdc7794cd76fb7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756d21da7bf6dcd4db9cc4162b7a667a0da2d65fd0ba49392b402dcbafb7dc98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9accca7374a7dcf27633432769e786f094f2e3ef1965d5660d7b4dbe69aa819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3518d7deae616c0a1c6b45a967a98cc28d4ad890bc9c5b6e216c39fc1d71ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49cae53b812a0b3f710721779e72ad2a64f2287bd4b7c1df8aa618dcfc520bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5279f6de382075414ecefa44326713efdcb3ee61296a20a450d0a238972cc0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f055bec935a7d437798b346ee2094cc2c98b7bf4acb1ac656cc4f6c27ef2b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05fbbc648157a506d2def1f99327f5e859aed39f7568d0222fb72b78ff6371c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba7f616bafd55d613b7ce613f2dcca7afaf2987424d5a032012f4557bb2a877a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41675393e357cfb62f5d416f08b7b8b29693882add989c5ee26191d77afcb880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60d0d11e50a9767d4e51cf5f49226569d829e0fa7728486086736b05fce6d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c0400bf1a66841abaef8fec87db7bcc65b8da6df2cadb20ecba49bc93ea1e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9742f12eaec817cbb00316938a38ab142f44bf4e9abba19d95a44bb056cbafd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86649a76da2156235cc6576ccebe8fbc8617062e4c750490df4f02b5a04b588c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf36de336c10d30a6b3c43a23871b923016ffd4beeab46aeb5992fbb2271d781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1fe7ec915909c58fc02cc094c40229a816acd5115549a79dcbe2f89e342501a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb38419e5aaba4ae1dd494f3213b2489031240dffbe4313108a7d5d1e2dbd93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5cdf5a329aaf141cb7e7a5f3038911ad193b2a7b2cf7d9959eb6f12da2d9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66fcc1acebad8deccb5f65f1d975a2a183357845c50460bfcbed0bd1fa7e763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2495aeff6fb2f2edaf3694e228a602b49c57c47498ea1178e887ae4c2052458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9459fe6e4193466af5df891cadb70c8036db815dff68b790dfc1640d14f6a8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c71c9088e23b14d78474fe251d1b639825a791634c16b064d4d7d4f37187e8`.

The comparison calls the pinned darwin/arm64 `Index` assembly entry through the same-package bridge, using legal small needles. The source constrains arm64 to widths 2 through 32, and the checker uses widths 2 through 31 on amd64, the minimum of its dispatched maxima. The model adapts the existing byte-window scanner and proves the first-match predicate. Returned offsets count bytes in the supplied slice.

The author comparison checked 7,936 arm64 boundaries and 60,000 seeded samples using 17, 2718 and 65537. Eight independent literal controls passed the pinned native entry and Lean. They exercise overlapping matches, malformed and continuation bytes, final and equal-length matches at the maximum selected needle width, independently misaligned views, and matches beyond the end of the supplied view. Returning the last match, dropping the last visible haystack byte, or extending the bounds to include the appended sentinel match would fail two, three, and two cases, respectively.

Return semantics cover the stated caller-supported domain. Architecture-specific instruction layout, wider amd64 AVX2 widths, and native execution on other profiles remain outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
