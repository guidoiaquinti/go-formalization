# Independent review of `go/types.NewTerm`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The native controls check distinct equal-valued allocations, nil type and the retained tilde flag. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `af3a824287a27351d6825b66fbcb974b649fd175fcecf9cb93509ce042f413a4`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `fbc9486b5af51586e156fab7cf74737788ec8fa0811b13b209b8f37a849f59a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb7778b9a5ea776a94cf6b376118df4ed3463b4865e2a92852513e6b8d76b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bccecf69cc1ac96575f640eea09b4eabacd26ea1cddfb7474cc39792a87dc6f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969c9c061a6c1814da83a7066c96db4ad2239c8a9383bb02927b13b0860f9d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909c4a0ce4de01ef40873f278d1b32265a363cfcfe99ac66448a9c72a81b83df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4509bd6951d795cd2616ac4f6aa5d927d43f04bb3e6aeed3c520a82728dd97a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5bcfc49e3ff8e15e194fca2e58ad14e6a9c4df08d73f03575d1a59195e2656f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6596aee5567e3f135e675b17d7b0f36625dcf2deff7f51d8868d658f4550f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00428be3b9ca1899cfb516eb50811514e5c426a660a2ea4e54398039b82e4d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fb72c6e07c1fa70ff42471261ff376044a3b207cd58d5b1b4d0bc75e14a071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fce797dfcd84b44b9e1e85296539fcc7800c1a42ad0e5478867f05ec70e2163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a40a30b442f4f6d07f70b7ed13b0e702b420b1ade91821c7c9028796cc0eba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9b4a95497d41aca8a235e5eb1e8895d83d349affd827f53e0f807e9e8dd5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40e8baaea383f56be35b139e32825f37fe9665ca5b08d5dbcbd1d06ac908aa7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1913bd6c2aa1dbab9aa0a3d6a0c4ffec789cbee474aa2c99d0201c266a5ac434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76fda0224584c71b3d54d39f6a528f75fec21fcc8cfa5842fcc28e552d098147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8585d00574b0c22df98bde7d748603c3a8ebeca1b1cdda4593de690726fe8ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be8a135eb1a1e205c62641191ae86a3cac1a19755ac6b5d28ff5adee078e256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bbdd6276b90c0277b3ddd251312fe607d4923d76e7f082f0b0c09327d0c275d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8517dbaa47123624e0ab853bd7490b0ce37e2fce23c56ddf54eb3e5d4fc9d917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0527d137e1d591542a1edf4a2d2d12c5873f5e28bb3b944b9fd2ab67113ca6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `094b0290a87ccb15633f8125240c0b9f1bf7eaf4c2dc9648aae214342cf40885`.
