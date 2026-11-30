# Independent review of `net/url.validOptionalPort`

**Verdict: FAITHFUL**

Evidence SHA-256: `fb4b4f2820b4bf0787e6907f51abca4092512bf3294eee91e81c2a8bb76751c0`

The pinned function accepts empty input and colon followed by any number of ASCII decimal digits. The theorem checks that bare colon succeeds and a leading plus in the suffix fails. Native also checks large textual ports without numeric conversion.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. The registered controls reject treating empty input or bare colon as invalid.

Previous fingerprint `581fcee4d938644b6499fa7c0c2283c01a4c38612dc82602242fa515d08a4c7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9fad13c5227aee1c7a4a1dd494b7d46260ca462a504a6db8b5c3e406c888936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9077451ad84e82b6411bd976e558343b97ce6acd00fd5bd883ed51abb924648d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed8bd6162c5b26ec40fcbc5a9611224cb02d558c54904fb5798aba643912677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a125f197244b47b2188202a7c48ac8f39bb337b9301b01f511499df03103c7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8527eb9c3c0d4032fee5ed63f7ea6e0dabc5f886a5cf5559e7217a1583bc0930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8ef286618716311f4ff33d202fad90e990867e7b43b802550a32010ee42de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9359ecf18e74adc67df2c2e8d27147da8c778bc435cfa6c8bcc595abd0d6d0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d558a9b593de0b37c7630e582e0d213dee894222bf3b33f77c02bdb6e9f0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a53826ba49ef78084958b1b1d5c611dff38f144a454e86d8c9c3009d85c014d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed1847e2fb6214acacbdc21c4f3073da97dc926587f0060364d3ffde9d57bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f386ff881ee8cefa6934a35213378776a77009e5da24003eb690cdb52e5a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4663b56aa3a72b845983c0b2e5bbc1d14047adf5d2c7e39f1cf3bb0af4aaadc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a5e59e2684dda8269c6edbdddd33bc2e2cf7e08aa2258962bf53a03e041f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020afc6ecc44e83710ded4fa09c70aa7a12580102e9c341a59828b680709bc31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48b1997fe4d08ae248d43e3f13759e2abc1660346e38ce5d34e9d039aa7cf9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6936a6f9fd7831e4a390e6b5d81cbe4ea529c83a78063efc269de4b265ec488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0415d13b8b391d6bfbb7a3372aed831d43c461db2d6f32e0604f97206aa590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7784e0e59009f3e429d1d4ef9e61d6f3220c0f3ae3ac41157031ed47291245`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd0b5c101a4ef2bc199c1d2bfaf201baadc2b4a210c76f340ea6d9d95470fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad3cc56458b704c1dcca2580559dcf43a465a9ad17fac66688709b4f236ceea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1380918b89d4d175097ddf83c00bcbd00804f346f2a8f76c5963905729eb3d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce61d218d8e10199cc76ea8cda08ff31582e0e7ccd6725d3a6db806b548db631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd36e146b9e2a0532d36f7e1e053d235b96211e278d4d054cd3c832ade526a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13e522874f712c5345e2824ab9e790efc764b2d3643e6afbcbec6d6619552591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6dc214d498fb050ec4e9e4f3a844ff00da1fa7aab1134c90d3125672f76d0bd`.

Accepts a bare colon and a colon followed by an arbitrarily long ASCII digit sequence without numerical conversion. Both native controls reject an implementation that demands a digit after the colon or parses an integer for range. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
