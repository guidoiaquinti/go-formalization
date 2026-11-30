# Independent review of `net/netip.Addr.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `41f2a480539e0f80c1e26a1c4484813981928793512ab0f64b379117cac56962`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `058aaf1f8f3be9f59495b1841b8eb83dee8e0d98185ffb5760e34bc749eef96d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da979e450c4dd10ab4e7fd6b99eec3ef51beb8504aa901ab4981cae4059ac4d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d8a96aacd59309e66fe8a5ef89dc47d8ed24cb18f3001f6cd9069d81c9a3b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b81ed38f5a605dda67ee8667e925200480afbaed4f819af5a853a6b59869233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec3635ad9973183dc7b2a257a33287562154f91c2cbe146f14e487644e93bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac480233464f4651437a92df5ff2e54280155cfce666b4454364fd85db8a20d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42ca058bf6329bf0d00464d00ea8311fb39e8db80cc93d1da42724e0f93b8fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2359dd454f414c94b1cdb4d422e766a5860618022e937473b8404c99e75db68f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0927c9f0def15001ab0c32f41a760d4fb8e1599fd23d957296269998b3b57a7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622f2edb03f51850dd36b3e428b0726d48d30280c48f2e828ee63eea4f20d97d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0617faef9a8040c243133312844d88c1d7e286987f156129320330af8548ca08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a95e83d9993fc38c8a01d0fb71477a42704c76a2d8499136b44e3712022321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910baa238b4a12e7b6ecd0b1d5201b202e47081a17b506b0a031cb3d88a1f988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e522e1dd9b29b7fdaa3dadb6d45b6456f1b2aa2d739390b7d8a2df7519ba06a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c9446c1a13f7098d50dad8f8034054b480f411f30d96e352349b5487991f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d1c6960999d234444c82f59eb2e396e28649148c6db075eab32793f2485b678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1997fce8791c24060b2e7edb769afd171fdba2a25ff4e22888374a8aabdb5bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df60178e2f6a6f5387075c5eee082ee3f939c17557810bc34326c3214bec466f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177bb2caf4493f565071f48ae8f8453df52119f14bdc889a4bc67b60ce8a6582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab2b91da46771ad5f52315bb4fe3813e7c29976aa4ec4cbc1abde3ce4659a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58bf9f03ca3ebbfac3c452c5d8bbdc16664cbf937d4037741b07df902adf9dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef9dc798e7ad19ef39f137ae16c81f8f5c6fc3156de375d82d30665b411b17e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705c13d6984e62f07a20b122d4ba69274282f4c9dba952b186b23087a10e3486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d1ab5084e7e3abd93b3327c8f6208e00957ffdbbfc2567662cf5535c7eefd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e192d593ae9c69d883401f98b8879da793007359697656b412997c80406d2ff2`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source splits invalid, IPv4, mapped IPv6 and ordinary IPv6. The controls distinguish invalid IP text, raw mapped zone bytes and earliest longest-run compaction.

The direct comparison on darwin/arm64 checked 14,336 fixed and 195,000 sampled observations across the four address profiles using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source emits invalid IP for an invalid receiver and otherwise selects one of three family formatters. Compressing the last rather than first equally long zero run failed the control. The differential replay agreed on 14,336 fixed observations and 195,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `8849b1107f63ae6c878ee80b2d5ed54df08bde517f82555dd5b0cc9c6d16346e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
