# Independent review of `internal/strconv.isPowerOfTwo`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerBits.lean) · [Comparison](../../../../difftest/internal/strconv/integer-bits/check.go)

Evidence SHA-256: `359c595e59820bc71353d1694d09451097c75cf3cc1b097c4f4724bbbf927eb4`

## Independent review, 2026-11-28

The theorem fixtures and control preserve zero and the native minimum as valid single-bit cases. The harness exercises widths 32 and 64, with direct pinned Go execution at the 64-bit host width. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `58a69984e1382d3216d7f4c6bd849b6d79c3c9505a58e7e6920ebe4e511626cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43539af5207f9bd726ec15558c13b40b60f0fc47bbbe39e5d8eb279edbde133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e8dd5e4cfb8493ba14223edb75a5c4b3c0eab6385dd54c0d6ac4ad6f1a21523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d7dacd8d0cbdef7323163960e505c6dd42545f78f99bc8a367ab5209049378c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58aebc900b3cccd135be36e6e2622f638544aa001e6d9b3613056c2372230db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c8dc81bf094fdc50307a0c0b7a2df90e042546d06f72db9554225a7672b901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cbe9e2e34968d63ebd97386f3bd1665ac1bc61335edc7ed90951c80a6121443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aefa06f25a5159d603696b4bf9e37501651a97a5087e06427118e30117db6f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ed1bd89eae51c644e2f904480ec5887e3d822451ce33205c5c515c5ba634a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf18f52571977a1a26a3098d6239744ea9d0f6120a8385c5a10f2960b5b0dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663c9f9ba3cda56746e65411c5a42397b81db1131d5811244f43555d88e7e258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eba874dc34a89fc8068702c054fc08877233343579f7dce3b866d60560b807c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22bdb0ca44478a32b236a8b0b832b0b54d302f30bd76664e5eab4a304ed3533a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d229f1f3a4b6d11ebfcf642919d8fdb96e226f87c61b488ca6153278d98e3d85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0ca229edaa570ebfd8e992dccf9ed4e6fff2612888f70d8f1835f20d87e437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a08e7ec95212614eb819e577e4f9535f9ed90517522cee86d9b36d4f2aa5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6d8cf236704a15f4f24c5613d6e11f504693e86a34b8a3c4e205384267b003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c28aaa147761d9cb5e7cc52cd8b3a31ca64d24018bd50c04d05b66df345010e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01d7cd619235c5cae694333bc7ae99f9ab9fb5ff6a8b02a426f58e831193db4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557029068bc63f04fc287aaf6514c834e5d9b46d47fcd662055b0246790e5b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f5a4d2575380b01bc7aabcb7fc6e15687e301ebf60b884e81e1a3695d5b46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f87ff75c3f201a876c7ffd2b9cce6d67ace8e5091c3a7a49534cbb273a090c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `065381b6d20843a64d7bca925b0e935bef4c231ab012f9859b619581e2848b6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2e61d19327b891c23ce571704a4747e28266c31486a5d95c356fe443928f4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ffb89efdf96be2aafde1d9833aaa8115c22e8c54cb97574294ff36c617ac68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e5a6b9d337e21aceeb6a2793ca0b8dc5d9e6de384cc4f9d7094e01d6179d56`.

The helper recognizes zero and native words with a single set bit. Minimum signed int therefore succeeds, while its immediate neighbors fail. Positivity checks and a sign-bit shortcut fail the independent fixture. The author replay matched 60,258 native 64-bit words and 60,130 additional modeled 32-bit words at seeds 17, 2718 and 65537. Native 32-bit execution is outside this review. [Model](../../../../lean/GoLean/Strconv/IntegerBits.lean) · [Comparison](../../../../difftest/internal/strconv/integer-bits/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/integer-bits/review` passed 15 Lean observations and ten pinned native observations, rejecting 15 altered results across the group. [Reviewer control](../../../../difftest/internal/strconv/integer-bits/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
