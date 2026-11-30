# Independent review of `net/netip.uint128.not`

**Verdict: FAITHFUL**

Evidence SHA-256: `997ab5a100f62164b796e0e766ca07e63c79fb347f4871792f431b052e58cb6f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `670a39df6ddda30a6e209dc85612a95275bc769518475b9c3d1ee98783c2882a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85fb78f710afe6ee9846109ec7e269da7d826e564ca064364645da7b35205a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6674890349b7dfe52979432e76eff3afbbbd86d7e3e606e7c2d90842ce58f7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `821671235e2096e878d235f0bc10891d06b3d5e9c4495894473437a77e8ae4bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8cb6d935ffdd0f214d636fbfdecd8e8434424b578cffbf41c2fde135081e6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e6b643da63b710bcf7bc62bd64ab98e99c278db0beda54f2df32f57cb8ffc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f22c95189afd6aa0d86f09c2e7604414324872387669442429bf2ec45846f28e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15afd1c22dad8b9f5a66a1565e29212f0a8c58e5856b65eeea86942e81d74e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198577df43abb8fe40f8280be642e260282b4b9942d202fb4df197f93e022885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f895cc8a63390e39f3b734c9a8a90d80e7d13aec6e9a7ef0dd7434ac03e05b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba19ffcfe417a070e4de3fe62ea579224ea5e310d71f7360b8bd83da97b5aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c97a17675c616c19dee41c247af4c867f8fa3bb413235e2e1e49e179aea062e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d0b2694ef6c8b7f8aba5370b74071de9cacd8af4a4ea4e6a6784c161ea9236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5148f3bd93ca6b2b164d7058cfb919e4f5c97aa69cc5a8d4edc793bd223f033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3240ddcd33089de373852058765cd71552845a79de31e2ddc6014e5d26e87cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38987805cc22e25d12db55ddd05b9122e3808b384c2214b94a5de27171f66afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2cba1c3fd641804b29dd0d9f0267ca05239c02b8199b79ce44cae5be9f8647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82ba75e06a536c2d1f2dda904f6cb292a93a9b8c26d393c37e367135f592b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a319acf71dad6934bb7984dc970d1fd4fc3d0afb87789dc79d11631c24da4d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8750e52ff136f2594fd968e89e7072957119dae78355a988963b1dd7ab7fbbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25775e80cb89f180b4ed263cc2ac578a18440075d38d6ac32afe112af695c8eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac6b05833996dc0f8f57f7cf767c609755c0d9ad1aaf891ceaf6dca2bbd29381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f37befc3c0f3de84afd428eac0bdadc5051c8a0217abf16091e1fb4a09f143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a259117ea35b09250b0dae547239c4bd46e1fb209ebc35c1123e0c80d5de28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41aa8c56938c2d419e7cc83ef3277f896595da7b23339271bd5c3d76f3d23921`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. Complement acts on each full unsigned limb. An all-zero low limb rejects a mutation leaving the low limb unchanged.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source complements both limbs independently. Leaving the low limb unchanged failed the control. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `a6ac129fe2705f84755ae6886a4f75ff1da2339d679ca1c73c3e5c0fa6aefbc9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
