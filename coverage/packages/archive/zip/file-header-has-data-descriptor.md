# Independent review of `archive/zip.FileHeader.hasDataDescriptor`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:344`. Tests only bit three of the general-purpose flags. The author corpus covers every uint16 flag word.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected returning false for every flags word in 2 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `eeff04e3fc9605affa71e3bf763eafac519de1c59256e1ee3faf91b1ac073326`

The observation uses bit 3 of Flags independently of the other flag bits.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `8cf47d37b1cfec0e6e412c9ca02401a985ad85aa22e14245608519d69d459cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b09cf29342ac465944132651919412079c8e9a3535f9ff8f610f3720db95fdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c1628b499c13020a96b51f31b70f15ac80e1e8633fffd2d8306d4c8d54ae3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb5f53e806fb22121f50b08c05643631cd0a5b0303814afc226006b743f6a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947873a1a6c238c09503187ef3c441344fb1d853b7d14a9930c9f461635f3b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed68c9dbd2775fa41fb007e28d8d4f348045fae37c3ee07b469ad903e8b2e06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644ecaac2dd73f4a80383cbe576eed6b7891609fad1640cfb5642f2a6bc9c1ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a29410460e9df59c222ae62bf002147260303bc8e0f2d22c50485747323278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `442b0bc959f87f905d290fd69a5d16eef97f7073798a2004bbd9d3d6528e701c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd4920be77016980639d0f5db14e910e19f9a0768a60809172fc74312e3e4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e10da2d299e33d958e306a1661583d9d713c6432767353b5223c862dcd199c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc66b1446a30b2467ca4e9c5720e6e8b017962ca8a55292226c9ec4f549dc8b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8568bda490da770643df103d25e8b459487f4833370af9b9924396b29d07d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1083cf29f3ab0a2165eaa0cc6d102f8192c0331505a6d7906ac62119328adb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d0b11fbe3adc51d79f9c775ed97a2b2e7fa51d328dbb59539578efce42aa1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0632698f269c619988ac0eb36d547858768a88aaf6ae693cd9e8766ad080a7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2ff3100cd992610db301de2250eb101b2363de399e5d96f48a1f9ede3f4b69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1215fb3f1b32b9db68fd0637bce443b73711f0b25b11f757a1b7436fab8ab2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0e92be52c9b7d92e86cc22d38db83eeaf031f5a4156f70e8b8e5fee7ef4628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b42bbbf97967d4bc7f66fad9b9b141e2f352a5222d04f2e598490f9ed84f5ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f0555c3e8aa1c42d0fd6687dad46239c43fc4823122ac4d27d6172c14e902b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4adba2a42669447817b40adb1741be967014878b5e3b92d038cf6834a14f7285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed608cb4b867e5604be946a737d1edca4c9154e6173de909d1b57e1383db04a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2757f72a2fde6a03f6f562adcffdbd299eb6a58029b21278034405a3b80f4077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de092f39e73b391cb4be0a607d9b161ff6fd0fd4fd9641360d5663e01673dc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2902c37571863b1b4508f1d361da547bd88606679e9e87a0fccb24bd8520655`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
