# Independent review of `go/types.Package.Scope`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Returns the stored scope exactly for any live receiver, including a nil stored pointer. A nil receiver returns Universe.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected confusing live and nil receiver scope behavior in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `91b89a7d298f3426669d8d236f15cab5134f2ccfab05c3afca434f65b2cf998e`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `fb75c9a405fc359b57459de322e7ae37d8f3b1dd21cbd378c7998bd492bf5f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faafd7951ad01a01d38d3a5b8255a11209aa300e821b51089877c0d65a56f606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4831e01315228b848f2d5567d521971d972266811f07445a92fbd854437b9da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af9febcfffdbc81a2bb83bcec13a5ce43ad9533757104d6e7965271bbd0ee49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ccfe094deb3fd55b8323d7efc4cbe8d857792b43c2237798e6c605712265a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa6ee31f8c0457624e88b8b2943f2ad9587db6eccbca096dec004358ccd7fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33bbc3c0a6d4a7afd6c5b053c71f3f0e68cbe508b71ea6c939274d1c4b8f2b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ea7bc9cdd973b649d82c19621a59bbd9426ba6c0bd0918048b91f309c601e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62082f40b3dcf24672879cfff62c6ef81e332ddb470cccffb4af3c47bd14fc3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f04b0b80b38147f82c94b1a4aa9608bb6c7d1e48c99f127c21221b16d69b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3edb1944e521c647bfde27c03816df1a25a4a8f30b0b50c7798614dbfb2c1fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b91ddb743192eac3ad13b4f344f33c600e868db04e7ec5a94a870bbc56f211b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6617e160d8683aa1c85700c5e9121efd90e4792e4076ffae39544e20d2654b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9626884b1fa8a245470ba74673106f72ee5801d3f071eaef3db7a4a5cbe54203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa0af42f4e60fe04e4ef57cbdb361ca0fac0d5f0c30ef535d31e672538424d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c34bc1abce7f5193e2f8568ee4138e35948a1bb81f58ffd22d34f501a01012d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5f9141baa9f61688eeb65121a7c7590df20313d632b27fd0f2ca6c3c0b125b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c40baa7d58b25c2a6a87ae71c0bb1a8241eb4f9fa851b3a5c1ed42608bfbe4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `807cb84924451626f298d39ac51bc79229acd569593b877b3de32696e5a9cc76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89fcc8846f1bf4b25e2fcda9365a3544097a102257b50aa65c77a4792418675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1cb4fcca72bf8c61fd1729d6b373ffdde06b0631d58a758849eb010fa3e2d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f903cdc182aeee21001febc777b018b95be529ec9ca40126e4f6b7c478d26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db89d0fca2e51ac602645ee355336a8e187dfa654d00ea5d868defcafe3e653c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31752d4c0f12d4f3f93a09e7b465e6f272a31cef15fa8f55d047d668cf51a0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c864dbc849ad4c43dfa03a6cdfe6521f0d08415d54de96fc00aa0a270316a33e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e06aa806be2151e65be4ff785efc4aad8ec1dc5b57c5e91d25040d6de73f7e1`.
