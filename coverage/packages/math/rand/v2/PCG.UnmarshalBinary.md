# Independent review of `math/rand/v2.PCG.UnmarshalBinary`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `203fe320393a429400d76deda7108cc22d90d58362193ab8d41179c2425f236c`

## Independent review, 2026-11-28

The pinned Go decoder checks exact length and magic before assigning either big-endian state word. Lean mirrors those checks and proves preservation on a bad length. The native comparison tests accepted and rejected forms over 8,450 boundaries and 60,000 cases, including raw bytes and varied previous state. Resetting the receiver on invalid input fails four of seven controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `02d5d57c1489f88f4cfe1cd3739ec50d93765e90bef9aec7a499d3425052bce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8936890cd94285f4a3dc9e11637265ce1b5992ad86cce59a2370794d8356c188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077fc2ac09e793b8a0e288e883bca28d317a4b07cf1155bcd5ccd2a9d8e4efc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c3e5261f74ff0daaf8c5c8c9f610736bd7852ed16b0ed0218380e3c3514693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296edbd69abd58a858275262ddfbc8c58515dd18e7ba085205862cc9605114e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc61f4d9264605d4987bbb635bdb88b8a4b6cd582739d37df0623bd9c1ae7da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de2fa10445c2b91fc83fa59ee3a14111c642f687042a9ada9332e266d7fcb5bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b490c468b5f6f1160483febb3ca689ce3a6ebe03faba2dc3bff184ec725de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95920b46c0611743a09556058726acc45e284dd4beec4920b32760ab29cf82a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce863737bd5122db59880de77395acfb215e5afebb7ce1ffbf0ec3901279b08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d689d2de02255c7640001844bfef286b9461246d7ce2b9f564a17d94757cc1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3f46df4e7694c4160dac915721539a53e224d4ae64b5faad8d4369becf9d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5daff355d8ad9788d3732b3644ed87ddddc3db7914f9ca290d7687da9a05fa3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc1d9f030112806ad3d88d808bbcc6c15b4f919bb682dcfbcce9c9f06e26b50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da926faa58ac6ac231e3a099f452b2a7149e68039017edc742f5d7f3102576d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `894e0229344f766dba0ea391ecafaebbbfc9476f3018b03977c43218b4967662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e21e4747093c9d32ebfa8cfeea204fbd4606bb80db6591ffaf61432a54c979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e026899c4e5c5d599cc855121b3a0e91f079f021157f75891fc0742f0e964b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51562aa15ee74766dbd7dab6ba35373e7b03995c2166e7dca2c0ce7344847d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fdf8be3466ec65f0bc49ba7ffc23285f500113552f529cc161c23b1704aa19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29caacba1240ff76ea5af3dbce40bd90f1c1c45b77477ac8d13ebb810d73ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1bf4edc1813413bc890a7b01d25b689b291a91dd697bcf2f9a0c87ebd28d38a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3538567c6f2c9246ff691848299b3e5d1a25af5fce6e75890248eaabfbb67bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13eb7c16e0892da9793c2c693b37ada6a92d16dad0745498674eb44865135e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813b51f7f3035df85a77f585bf42a7e667298a2d34fdd836a8988bee56f6cd2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860fa86de2ae9812e764a6cc1da1862517ffc336bcc8624e10a5249dc32a6b10`.

Requires exact length and header before changing either word. Malformed short, long and header inputs returned the exact sentinel and retained the original state. Valid payloads replaced both words. Clearing state on error fails four controls. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
