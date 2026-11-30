# Independent review of `compress/flate.hashLen`

**Verdict: FAITHFUL**

Reviewed author commit `f161012` against pinned Go 1.27.0 `src/compress/flate/deflatefast.go:161–176`. Count three uses its own 32-bit multiplier. Counts five through eight shift a 64-bit wrapped product and then retain its low 32 bits. Other counts select the four-byte branch.

Ten independent literal fixtures passed against the pinned native entry and compiled Lean. Returning zero for unrecognized counts changed one fixture. Selecting the high 32 bits of the wide shifted result changed three. The runnable reviewer program checks the exact rejection counts. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/hash-words/review` from the repository root.

Author evidence passed 66,240 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope is the typed integer operations. Hash-chain and compressor effects remain outside scope.
Evidence SHA-256: `b814afa9b01498e4fa80d591350d086dd7aaf2f66de9c32869bd57234be52c12`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e2af1ff807c6582f5a8d835dbd2c53d4e6c2cf8b17070e6171955d8b2c4de82`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a08be57d6fe4aecd16f231a8ba734b9055458f15139c9ce96d9ce2e4ecdc6b02`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2fd17b876eaedde21402b30562c98e7e2795140324369123a5eb88bbb0a4d984`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b0e3994685fc0005716d2edea86a3ddbfb5b9c29f5290b26667701c30e26b0ec`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57d7ccff8de2c057fca14febc4a21d31dd7003c2b0def00713e41307f0ed6126`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c86167f57e7c74bca9c775fbe8227c59741d5bd0d200e49824335d7e6a414427`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f7453bf51879121e72b560cc87f7642d05a68be2bf434b76376328857bfbb305`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c5caf3b5425e124b0ebb56ec351f8419c91608f6bd7af0bd17fec758021a8705`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `72a4f621051dcc1c1122d8206444c3e55952969dffab1491eda101b60193b5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fafec472d6e3243f67f169097b169f9776ee3c0cdcee86de8d423686530813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5ea8dcf80b200296e2f20b7bddff0b072228dfa8548ffc1fc3c9f9cc0f98db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b830768139302a42caa5a157a37e5563063c65868a84b7f590e875b3d13606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `600fc26eaf351de0b665de508512323c4bb9aa0360f5aadbc5d7a642d1f3ee7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `818a883787e2ecb3be639708d83ed611de701271a779d063340564a5ea1958bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187a22271086313716fcc50a369de5e0f20d5a5481de0b43459530433ed9255b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e98b81702974931292af363aba40d3928bc8e4d7e43c0b3dd5a4063f45c78ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ec96ed30ebac98da4c55c689a85426b8c31e65f76af430f63863bdcc9cf7c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae71a34a40922f11de9c71580f0bdf4ea8435403dc2321e674ef05c95bfc15a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e801d568a20649ab5dd892a8c7741b8b9dab9b2d2a79501640ef838a971bbac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e8ed7467ec63505f7665e742ae763b15ec0ab25e60b8645d8e2f763147b0054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc8b3f74e1ab083b7d2c5c41057b5c8cfd67a7eede3b9223a04fdeb196be2c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f6cb8ac53602de77fa1169bf0ea6b36ac2e8a87af9cf237fee88ec702af105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f795bea39eb61daa094cf642ace275c28c34acd4dbb0c77f9ba719f9bf09625f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `900bf711c968cbf3d87f822042ff84508c2d51083d983bc4eefba34d55114825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906b71b87ba23b127622e8a1ae8e93f222e4e7f9dcebe1bd440ed0e09c64e317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc29514b8fca25556035ab53e3022e4e63821d3949a417477c7c267272fed6ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a05a58b0467de7328bd3570a7d61043de58cb21ada8ad45fd01925decfb67e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c32889fa3a9292f8704a919eb9467324a5bd9c4159d3a084de7e83b883aadb82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f0b27914f45d7a7b73c28ae7b87a1371f59a936b3e7dcbd15bec11d95ecd4d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72380567b380a0875bde7b1136fcb807f1b42b400821e965d3b6fcd96a754037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5240ee91b2fe1762b7b4e4328dd047e9aa21ba548bb8a3292ddbf50731a68c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd534d35a4af99c126f0cea2a52613700ea047877c3716a0e57cd77d1a8d6d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def74ca6b5a1a9f1fc6e05aee4dc9fc30825b58ca6d713ae9fb500b16d3fa08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2794fcf52f05bb3d19d55cfab37c01c5bb7b3357df5e39d4c8a54c9847dfcbd6`.
