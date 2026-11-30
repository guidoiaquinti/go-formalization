# Independent review of `net/url.EscapeError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `9bdf57661c1f9d96550b0833ee50262d0a71ef31779e662dd1b56075a0896dcf`

The method adds the fixed escape diagnostic prefix to the quoted raw payload. Lean models the Go quoting decision for each rune or invalid byte.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Using unquoted raw bytes changed a fixed result.

Previous fingerprint `a9cced4714e73f39dd8b3e0916c1c5ec481fecd28a65d5a76bad941634425f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888579f8c3ee243be586df64d4736a0c9868365e50001d946aa7f1d3d4e88574`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d128055cc678f50e2a92df0f20a42b2b0e8d8566461d6eb39d80ba19a24d376d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ce370f25eb7584380e9910f8c7c9a347a615eb47c43582578bdfc0fdbd7f173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c954ed962bf2145525691ffc5ce4b2b81732d9c127ca663fcbb783afa7cf0012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d38f3ef0cbce27f0ffe21ab84fd8347fbf7b2b534983f7aeaa0e9d975a01122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a8180d115de730ae6a36d0a7f3447981d470761bed1c6e170199ecf338a582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa70253fb096a7979792cc3e94b0c903208ddd0fac16e9232efc8de83616023d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9861acf00acf612ad26cc075422a4ea6bd7ecda25cb4d62a4dd04842c0c2ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea4341d6cb3fb598dc41cf949d3689d6e08a59b17820340433d4c370d0f9812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8ec95e7d028b06063e12635ba883e415cc50b44112104918ebb2bf833f8622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39531350f995c88aac91ad876af782046008669ff61e6ff6fee2ecd836fbc25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8297beaaccb5f404145bf74f4495ce92a2a01029e980cfac7cbc99015aa53d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec30d69ccf25d6891eabeeef50df3b38246859cf3d479ebceca22c97a48a7eba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `403bb0639ab6d520dd779c40f52f0a529e11222925da0919df384d88900a48e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd29ba361d308d3e6d675f19cbd8cdf5e98140cd1c3d6006c51ce298b83ea387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04f3a49f8382419602f2c1c0de93387528ad85a51a733f77abfffbe3a9d44bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f406de826098f1fab4669152ba826a1009e43d781c08c8eb7337c508a1e6ff22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364ec2d5f692ea2550fcfb4358b773a1d9f9a0f7532145b7dc485483eca0eea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9eebeace9b2bc7c9e2dab8cd5dc572f3027b56f1c418083f2151571bcf25b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87251d9284a07286361626b68f35909d2028050a0aeadf7160d028ba24975e42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214091a82a6bdf58f3aca83960d066d12f045295b4df7b5d56c0610ba98c6dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e03be8c374c1bf63eecb77fe50c67ce61c9100fd7d74a0b390c11268ad95ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50be7d0fbbfe040f959c6d9324356cbeabebc41176b7e398d8451b727b046d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffd97600df6cdb92d21a702e4eaf50b65e1ba1b148292534bf1021286dd4656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b76716db078f9781cb52fc76fccefa251693cc6902c16c20d8110bf7713bbf8`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go adds the exact prefix and quotes the original bytes. The independent literal covers malformed UTF-8 next to a valid replacement rune and two nonprintable Unicode code points.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
