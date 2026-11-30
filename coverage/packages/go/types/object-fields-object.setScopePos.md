# Independent review of `go/types.object.setScopePos`

**Verdict: FAITHFUL**

Evidence SHA-256: `d5a4b16dc05797a8a3b98c8008ed64fbb0ed0bf66197b5f3a36287768e8cd85a`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `e48cc1a807903d3660ec2ea287bf3bb663b54aa62593afbaeba936b2ffd8700f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644982ada884bf35ffe56c8b879e80787c314cf948423d335b21f69273f25939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c21ebb4cc48c2b3c779027451e44f4dfb24b685b066fc5477721a017e20b3c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1602abdf1c9b39de30e494be4f3a0a3f42263e04fda1945bf301c740f3e02be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31e13b09c7baa8f0ed80ccae0937b7e2cd450ced0b6ec057a92e0b0190720a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `113bf51e1c3c3f2e73e5a1fd963c118577c1c6b049df6b2f2720cf26fd07e4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bcd98fca39ff58eb82e85768eae79162004debacd00c4822869e5e1e01f470e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b6845e228977628d7301328e58155319fd2fa2d80abd8ba7091605fe14d175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01cbd88b5c4fb32ffd61cbb0d0311c6e5c18d0c247325b5b5e2097ef00e9ef83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ddfe77d6372375e060e3d2d765dd02e5c6099f2ca55d4b057c0e285d1a861d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575ef181749254fd37a5d606bc01037c83214e7e7c0ec4eb5f81530cfb7f9af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0408c07dda347a728cd5554a187b1d0b99c1bad3aaa0e46d1760aa9a26cf31f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cec10b04b2bc31a9741f62cdd5455e684e239ba61ea664975fbc8cbe582e789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34bfe9bdbd6e9373567f90b72c73e21baf80f525875ef087b9c768931560024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0be74ddced4243a43c10213c71446690240c2c04817a30b99c46390a88d947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcea1907e020369bffb9fec2b6686ae7ee1c8f373fa31d6f376da003f18ba7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b84012948c1390b283b6885b9a42c62ef60b43bce636640afb45bba91b247ab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131c39dd1e68d3d04c332b6bee3ba00403703e2eb44a0e4e12e521516b7fcf15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05d1ce945c154da5c3e103bce5815d5797c3fce886b552c43c5966deac953961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3ce3d05d2d2ba256c8d3bde75ca406563660acf873dd70585149b93d19eb49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1dd25907c000209e06fd42004217363b57de5da439d1dd9304580e0d9b15c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aebcbfb8ab3957eef7ef89f3a09dc56364678b0f862d06abb7220699b473b906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1b401b5effe21959cbdbe3928075210880f50b906849a879fe93400599a1d18`.

Only the scope position changes. The control checks both negative and positive replacement positions.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 2 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
