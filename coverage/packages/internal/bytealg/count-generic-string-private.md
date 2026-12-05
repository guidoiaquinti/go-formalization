# Independent review of `internal/bytealg.countGenericString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Count.lean) · [Comparison](../../../../difftest/internal/bytealg/count/check.go)

Evidence SHA-256: `a1120f7bd04b8cc7741ecc238e3a96b2469d213c233faa98c362ee5d1565707a`

## Independent review, 2026-11-28

The pinned Go backup indexes raw string bytes, avoiding UTF-8 range semantics. Lean models the equivalent byte fold and proves count cardinality. The overlay directly compares 3,587 boundaries and 60,000 samples. Counting decoded runes fails six controls, including one with a target byte present inside encoded text.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `e68ea27fc9b66b1a80c1503803a2dfc3bee86e516127a41f6055ae1cf958f56a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ca01adf19c89a019cd8de51b171d2fcdd709431844caf4bc8d98191d39da728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b3718d6685c5444e0eb6882c7c3220aeb6070b26878cc6317df0b95bd043e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9710c5b7bc1e9fc3bf332b3a701b82a4d1bbe25970a2878245aa64b0db515836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53bd2e8eac115f7babd57baf4cd01e88a3eb16c3e4b6cb8bcdac7e89b4985069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef7a7ae37eba30dd77beefc0fd0eda8cf6feb92c7cebd1849c61fc06aab2b2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e63d3817f0b30ddf3b6859b0a706e0fcf62be584310de2c5feba1180273a0463`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a844ae0953cbbbf247889a5378b2e59a819c564a75bac6c986cc6db26687b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b6913f6b4e1253d2ccd6d26f6e6db0836f4bd035eb9436ed376532d57bb5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c775b6766938755c63e8f6a6ef2c9ea76d8d2e62a8a2913b86f0731527e202a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4c6551b776b831dc7867f5f7dead5287508ff45ffff9debbfa71d9214a39e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41204d25d00b4cda26ab567eb8df0c94d6de87774d5afb0e174d05602fc8106b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bfb0e6d047c3ec6c176d4581ea575543a7e1b9b0d57a00dbd96c4992bb45e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1469d6685dd8713b38cb71fe5c89afceab4ffb205669745340a2dac44bad8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e9ff53f9df6bd23c4224bdd649ba18387d90d849841ecdf97082718343189d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32737accddd339b9cbad58288028feecb7459ae1c9eab5b72b6e991f70bbbcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02a8cd33524556667871eeb141043f3688aa59728b1d617d2c68f8cd2b51594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33d45b4fec903d6068e4637343fd45c611d18e4c8ed8f4a190371363bb045d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0171430f01eba05fc0fcf4f63cc981260c2e5934d4127bb8d12e54a3d9f9d5bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e17bc6d91a59c0af6c7bbb09887ec47d2b01b65b8000f54474cdf7665deccbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc69effd19838651502bb02a885861688fb16b921468198461001297e67511c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3649b55369d6ccc1c36a12e5e9d1975bdc102b5119bd5ee9733e7c5fadcd2268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5ea6b0ab7d62a2d6a1fb9d8cc8be4a4c2b6d72d67cf846e6f8605f6013c043e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129b8701bf18d5c313d70ab7f0de94d56283cc2271d713f60c944f9b46e487c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8fb265a944b5b71d6c54b182ba55394516447e3ff890384ae6205f62c5cbcd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b765d376fcd28974388ec386b5af9bc07827640c619314987f128569010fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82aa92b2ed377dd751745c6368a281318c5db5cff8fb63d633da5a31a4c7be29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e650b549b9f4aade2acb12894740e03a46b12b675b3456025eec7d2867263a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c59328a665ab5d68131bd80efc4235b92a3275cea40dd0e2041b90b613f87c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2698f48d438b805550629cbc9f7def4d8aaacaf06bb28feb6dc6a6b15c22013a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9f3578db9a4cad7b60eee78adb112d7b03d5bebad095fa634cd1d5da167520`.

Reviewed 1abf5ea against Go 1.27.0. The pinned Go fallback indexes the string by byte and increments its counter on exact equality. The Lean fold counts the same raw bytes, and its proof identifies the result with the length of the matching-byte filter.

The independent control checks ten fixed inputs through the four actual pinned entry points and the Lean models. It covers nil and allocated empty slices, byte offsets crossing the scalar and vector thresholds, a malformed byte adjacent to valid UTF-8, and target-filled backing outside each view. A rune scan fails the C3 witness. Counting capacity rather than length fails the empty offset view and the vector-tail cases.

The full independent replay passed 3,587 boundary cases and 60,000 samples from seeds 17, 2718 and 65537. The verdict concerns exact count on the directly exercised Darwin arm64 profile. Assembly layout, memory access traces, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/count/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
