# Independent review of `math/big.Rat.Cmp`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Uses cross products of numerators and effective denominators. Zero-value denominators are treated as one and operands are preserved.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `c682bcd0b08e61860904f9f7f7c72064a71cd5202a7ac97674749e2f3f90a567`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `21f394a865e218f965e0557e1c350cce24d14aaba79e12bae91744375a0c61d1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16ecdb009094c657c7a388330a09ac61c512d449037c8db0bd7dfde8136ca400`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b38c66ce815460c465624d2ce37a53789f37af29275e8bc08c6c4f8072c7557`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `22de51b0bbe156f2745b9eb79ad2180063d76abbfefecc6973ca42cf08af9ac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5280b58c506fd9c9f6823f7082a3f34f3c3f40dc330e419949e4722bca12045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e7789c460a7ac8b3f7ef98d325e5184396a80f269f97f583aa034bb97f251e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6283a7780865aa0dfba901613678be499af22db48fa15927a1dc28bca573bda8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fde21d44d42ad75b5756c4f690e62947075f6ff79d01261fdfb57ac6d96e39a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e340fb8dd427982988bf1dd179d02c022d687889e741142c25002fc40f716263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05585e3ba805f2e4c04b202b83fa160b28242fa67375c6bdf795d5b8c9ea95fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa527585ef9685f0799b3a0c6840d65302c2d4486253381f018da4f4fb86e86b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21dd19b81b186d9220183cb2ffc021c479f4961d423c22d9fb72bd6d46c0f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c27af643d19a277a3bfe92480a9fb398dedbe6f3a685e745043ef1a288e2a2c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb0db8d8937146ee45f2c3229a6d03e2c98f4b38b26b1b3c2bc1fbb7d65b803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3ed85f322cf74f2abf95bd0c041ca9d81f41246228147e26fe59fc0c9637b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba12867cc45dc698b6bf197111a74beed1cca4af75fa93540f5f8d238cbc03cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97462cb592cbf78fd19ed3f7063f5fee13adb5b8c54772593b556e4e36a3135c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3883c415fe57a52ce1d5959ea72f60e7bc8a29d7f8feabb1b309cd316ad25506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10cced865dd5ef0d73814fed0a7d4cc8a1e97a50b51a32ae1eb388a1f8e09927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee6d14e3cf35c84dc5ce69e3de4c5e3f2ed7a1bbdaf6bff782bf385c0217b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6b11a25b68948fe3048b0bbb7b3e14b4fd2738a1e6e01928c3942adfca455e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccbf2f1e4facb150c39b99c439198ba53f4a84ef3602cef58df7929767569e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e634ced55664a1deff455d93d14ef5b617c9617a4632e53628937375f2febc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dbc6af86a95ec8ce7edb4eceeb33054e20c14f3e4ddfc15c8ceb7048369086c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd9fdf39ea0ac26ed48a963c32fef8f6e87bf17ece199d81ef5e788ae7b9b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6905aaf90f8e153a28931e816d02c70d9f18501b78f11270b759e5e4d083ab9b`.
