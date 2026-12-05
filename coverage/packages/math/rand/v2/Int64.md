# Independent review of `math/rand/v2.Int64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `bcc88992d01cc3d1c997d00e418b91011021f236edf6f6bd685cb194c39a7826`

## Independent review, 2026-11-28

Go delegates to the current global Rand Int64 method, which the Lean model proves by reduction. The overlay uses a serial injected source and captures exact bits, a single pull and callback failure. Keeping the sign bit fails two controls. The comparison covers 1,152 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `f3a2b3d959c763ccd910f0ef860ca17fbba43b6628718c1aa36232ef56ac6374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7eb7cd07b711004cbb0feed2972f52c186e299ad63d90529b38cbf4762b21ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ac7525c858c2d2f53ac2e64adb26ac4b8a2b7e1b3d244d017747f813d5242b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdb74656bff4d016764868e7185c633646d4dcf7aa5b0ccde40bd0bc9111330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244c9f79a05b947fd107e3cd39d366e8b60d6601d3d3418eda1c35f1f46cabed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f083907bc76036ec3563b9bea1640a2b2640f08173e0d0c4a24faf8e918d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `103ec6273c49d6b579fca44489dae09848bb149464e474a8af0ee0b4af823850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e2dbecce71b3f01e0808f247e5f743957f9c78341026a69a7806193506f107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7feb44056437fb8606de0b5f760a370e7308ab48bb29fcb49773e01a9bc3f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f64a48d2bf7e7545eadd4a8616b23c9e43590755fc5368c42e1a52f6072e8538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663f3f096274ed7f5ac6b9a69f709d6d41d9040d98801a1c4bcfb46e1af3b16b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4199a963a13556849cd6bd39f1b83f2e0d36b258801f92aa8a6981641c873076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd7fbd6c235e6e028641d08224d3335a9b35964cb6d63949a387ef97ce31f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c24405051ca74f96635d99c6b77bf94a21aa2d9492465169425758f2d8cca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad3e3eb516a968b6e773724782d59d58fab54e3a84d2adce96be52b8598e7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6c5bf10e638b60b35cde710c1846c9141175e080beb614e635db32146323b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11cd8b54d21a0d50858a37bcd077a1299bc132f22a65c4adbc8447fc9fda868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db34d99f27794affb9403a1c53f95a4a268313d51c914c4e72992d35ae3a82fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddce644c3c1f48c2361a150b2e8ee5bca3528aada8a9ff41f8b45fab00e5d365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d58959c5e61cd33ba447e5c2ea17f145d511db25df3f37b18d87ff67cff0582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbcb86aa2dec241672948059ff93b602cc764b308926778d04899249ac6927c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee6f5458f7f52a1a40cffaf532f1d147e8ce8902149b3484684596e71a79b492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56b30a7f5b26738788cba9079c6bd0ea3885b339df20c4a39a15076ed9d2403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719862b1f03d6f59256c024bfa5026e0f322a3c6ef9fc6ffb10e519522927b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6be5c7bab114e9b879decdd72eb6c0ea353945f0d1e48a2023255b9361b48ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7a04dd51a6d278755469686c3eb4bc7902e6e3ed20f182a235ef08649fbf2aa`.

Retains bits 0 through 62. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
