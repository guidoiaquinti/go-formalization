# Independent review of `net/netip.uint128.bitsSetFrom`

**Verdict: FAITHFUL**

Evidence SHA-256: `aeaecda63aeb564a23baa470ed68466ba8eb77f6ebdb26352cc2213c82cb7267`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f28c1386bfbe4a3375235a9885ed93d8f0c85bca1ab73ef0fc04ec0c7fa49d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9061c44c594e84a8410804634b1b1edd66d78509a59e8a403e5f5688cf3625a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff463b6719db701680ee68423bb303881d52a2744968b7459981f9f7d16de2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36e80c34ec50d2e22661bcec24c1ec16315b0e547c88058108da54af6c8de0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaa233305aaaf0c1b04f8c7e56be8dbeb50f9f2f5f57a252aa16b5e8c453f497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68e1466738cfa17aa1947eff6c15325cc0da92d37c7a40f9656a72fde80c9603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88482e5f5ee9be9ccdd1d7c3fc9d425f61eaed6f45d74845933c8bdb99400e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `096f9d74a8ea16fbdf59d892f20ef8ad2b4b8655ecdd5ac74bfec7ee8f285355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb43e1ec94094335b9dc8c01284c30586cbdee6cd6543166308ff8fe896f0247`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c1ea1351af8032aba9fdf3921d4cf7c27f4c7c88d97fb2d05b30a4be72bfa29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6fab87dfb3c236fd62d72d17ac0840d38abc6947fd3c3e6986a9fc9f9f04fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8588fb0fba40cea18489c8a747f81d4dedb397f91bd126a96eb9a9e2be07c742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `878220b495bc5d7096c9399a49554ace66baf75c806d0be3d94cbeeb60af8a15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975011e94bb308338fb056c5073757954e3839ec0ea0c759be68005475e894e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153377df89f3f2547fd21bdaafeaddba19a7972f440e8203d4e5ae0281e49ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52a155c93400b909e7b6f85097c71c6248dbce84b7ec38455144d13189a2989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be9eacd1870e20d3a024a8b1eb9a6f50b7d167dd6170dc8ac85365cfc278444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0292d1f4a7fbded95b8c73cbad88b6390a54a715de9c0c2e4c86d3d09ab0c657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa69ec0751d466097d0d8fcdc7693794744f85b1d547e75404a213cabf07d737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6471fd55ad181349f07a71b2882ae438788e3e8db72f8954418b7b0de431cf1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fb4edcbb32e797a17a8c3b3daf36debbefd69b27ecc464b021f499fb4a7ccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7ec5a97ed659e7f1f435a02b1436346c073f57f1c7c4b1c57e3ff6fe57a7a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8576049bb2e98324fc21be7523fc45218e91d802b3d3cbcc0456f5a46854b1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4089f91cca8d9404063c03a1e7c85e556f9033d5b64d133fab4a022c637ab22a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e907a4f72ba0997ab9ac41d812985105a3b697634e6f00e08021aaf80da0d646`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. The source ORs in the complement of the high-prefix mask. Bit zero sets all bits, bit 128 is an identity, and bit 129 faults. The fixture rejects preserving the entire original word at bit zero.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source uses the complement of the high-bit mask to set the designated suffix. Leaving the upper zero limb unchanged at index zero failed the control. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `aba4f41fdc8c551d64dce72fff69c961be305dffbdea9908cdb01129d0393775`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
