# Independent review of `math/rand/v2.PCG.Seed`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `97a97a0aec7f8ee26048924a10edc15cf4555bf97c4a014b9371d0fd77601865`

## Independent review, 2026-11-28

Go replaces the high and low words directly. Lean proves resetting any previous state to the new seeds. Keeping the prior state fails all seven controls. The comparison covers 8,450 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `802dfb57f534ff0d5c4f8deeb26ac173fcc68d3006f48f09eafb516901813787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed7ee1a49e33420eadb02540c7c84e9176014f0c0f41883b01e793c01389d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490015555e558acf1e15f4541cb699087e0cfef317b6ad16cf8790efa66c98c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0871bee398a1b182d88af81f13095ac1e28daa4929530e3557c3c145e3f1b8f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad25031b4d44be2abc9132073fc545337770822b51af05eb5324e313270eee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2e12d868a6c48024a235d3d47d6e5365ecbdecb3fd3b39ef08bb1531994e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2668ffbba7702fef5da9ce597722681604188f7c8b739ce2b125fd7512f2a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c9431a7edc384345d65e1f785bfc497fc4143a98f401bcd6d693869a76fb0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4df713ffdfce8704c696f1bf99674a2d7a9c07b84830bfd72674dafc158f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea6a82002b3454e993ab7a6904f58de215e248176e7cce400423ba30ac56205`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12b86056d96e9daba8f6e74a72ea53750c65c488393503aca35c7297a1a3f3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f59a3142b366d0347dc1c8b0aeaec5075999b1a0e813834df3b69317a7eefe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db7f8f55063cb21fb0440395ca1c84f8c7a38d25266363af9fcfc15a1ecb9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `835f34a3741ec2e282348eaaa4fa91c04f8b59f9756394805102a681d24bd6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4390a53fc124aa932688451c2a16d98a868f0b9d524b72eeb83f30aaad8951ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c670b1e32537e42a10bbf3a6fa4fabf851d25d706b870eb0f415158f60d42682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb9ad438d5f2b2e7879bcdc2ef7572c0e7e6e613809437ec8832204776c0dd91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2e95a5d90e407de2777ae3560cba1b490785955d5aef1da1cfc15e1db49a82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80183e871000d33d078ce07acddb9b83cfbc01e36914b2316ae3b3cdb97bea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e472db4f4d8602a5cad937d9c61bf1728edf2668219f49bb973d1035926592f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e94f1666a1011a752815b815be36cd96b1eaaf831543344844e374f53bc1d95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daefad031d5ec85653bf0506184ae7dcf2e077f5ed35686e58fcc1e2cee2eb85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fedaa8c24feb54d6ed96775a32851eff4bceabdcf203d51006a3dda610d66c1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cee107b7907d0052df2ac96bd4688d7dba6d0507dee9781770a8617d023bb98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b30cd1844d15c3dff338a57a7de6eccf824b61e5f49b60891cc05b0bee09f4d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f0c171e2b13d1a44173d3dd40faa34758ff90dc47d44c8977159e03a37926b0`.

Reseeding replaces both original words. The control uses asymmetric replacement seeds, with native receiver state inspected directly. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
