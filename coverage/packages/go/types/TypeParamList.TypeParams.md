# Independent review of `go/types.TypeParamList.TypeParams`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The four-element list yields only its first two entries when the second callback returns false.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `1c53b4b7a287294a241e4c9d3996a6b8a11578a395c683ef912a13ff442bc4d5`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `d757cb74bb344a2434f91fdb28992938d0fa1d305c07e9004070b6d70fe05e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b96a3fa8b4bc4589c0cd8ebeb329306ae46bc9fcfd05c1012b120c5f8a2486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9286c9659c8c607c8e2c6ee3f9b675ed82c16349b531f7557e33f93f5f9db90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cc5607fe1a8a380091434e84b44e9dbc6c0e40b2ebcf955e3e74cea548dccf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc8bcb4125f508cd4b1c4d83f00e70a82a39f3ed8fa1ae67d960146e90506fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9396945d6fcfd39763b1ee8653bef1fa00f429ab08950331006265bc20d24483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4e42edd5f17a4575f3bbc19d4085b0ca75a6151534a94706087609e8f6d9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13e3e3720422c7cbdc870839690d0dc4f68f98ef0921c438b9cd3ae15e04ed44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f9d37f4671548f88553f1ecd3fefa3357e7fc4ffdd5aec906b2249cd34e363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e287c960e825f7cb1f18d47123a33780ab4f640ee0769009f3806b8b501f8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffb423d122c0a8c54347555dc05cd789634b9c6950044ae4dccbb75cc04ff19e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43a9758d02ccff6e2ccf1fbb560758f7047f9713fd51104495e86e6bc25a87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff026469654528138abc4810d7374282fd8bcaaff8500e3f638f9a5f917046c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e09df6f8e3482b4cf6b7475f329e43dc34c9c7707d94b83f743e386403a0c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837a56aa42c1b48cd87618963d4e6cd4de049b1edd4daec2a0cd75be77db6487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0616acc916de6c1f81dfe34738beb641775529627355153937e5d60b5a8b699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4533dae2749c4bc6728165f71503a8b1a285319e9cef57009f7d01df19e3dd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f43a03204aba0e1e0fd8280d3466c99acfb8901cfc35a42f75ab6f62248d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b938b3600cd8efaa8446184694836d5479b9d2c02c8f666b157b58e4bf66a4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c40f072b67d2c552e27bbcb7d5d9cb1ff34d41dd862cc68122547e68a2a0c524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3062cf256c00d0dbd74d668d4dd69c25cd0b985b73e5232895c76b3e368480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0fff28c1765742a5c1035a46871aafd4176a1703129a4228e469e85c76ea8b`.
