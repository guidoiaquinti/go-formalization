# Independent review of `net/netip.Prefix.String`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Prefixes strip IPv6 zones, preserve host bits, and write the decimal prefix length. The string distinguishes an invalid value with an explicit marker.

Seven literal fixtures passed against native Go and compiled Lean. Retaining zones on prefixes changed 2 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `6b43618df2c0f3e562919c427486346b8215d9c5d0651e8254eeceac604a7c4b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a74a4e76880f0eb969121d4539c3574f0892fc9e254f5be4df822a6623b6f4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797ef10c012763da9c68f918a48d10ff18654855e88601e90bf31f2200330a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d13d2b747b60a9be7c5ee41f442482d114aa8ff06d9e52e5e7d97a530394e80a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fce584ffc17c3e69191c3f003ec1312125c671fe30782e800d9c489c46b753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002c3d1ce4eadaff0c0010b00177d0dea181990ad03cde7de8ce4d8863bba19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf7b378f3cf7dbf52666aeb0c80221c9f7ff284a88f0fcc0ba9db0681983915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7210cb10ae8bceca47d0faf7836c2590f29eb73503f347f3386e0c6c83d11e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10910c859af978f705755c1288cde756cd5cd78cd0ac2b1a2d49844530c893af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d6a27b33b5a0f24bef1fba34ba540d2df9ebafb2ea00037138b8488a920482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bfa38936e2f329559bf1baf900a612d67aad5e326f63ace85d41474a97902bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fda486d328ad7a9d5c030cd3e084d5a6e20a48ecc61c8e59c087ca77e8a3e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc304d15a97d4a6136bd9c396bbe0e332c810796f2a5c7530d2370cba82997d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b9138a735a44ad9069a3db784d4f7cc592432010ff4ce0098db3a177b401db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86517e177ed27c178f8f14feedaf6c42050c950a1464f80321cfdd25dac90822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d989451796b0860a0e1619b3ae038236427c429cf0130bbfaefdc6b1c55d804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `671f7664d55ac59a51ba02f40b914c3a98bad5c35be23f893e9bcee1e4b70903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9fda9c197cb86b129b0cbdb3e7d36d84f97ac5b469c106d3de52da8dbd705b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5afce70cded10332680c034c268d23540fbc4f6375b109f10cfb0078be9f18c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8232bd4e853fe8fbaf1850af6efd2d214f44abc946ad8285777ef6cb8fed273a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a110ec8e537dd538ba0aa6f3d6dcda214c4492b74950d8c13b4a6d0d59e581cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d805462f6c040c54624728102d843286f1d9cd2a7242c1c18d1a8fe8c19f3d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1df3465a4f56d1f4d464620a2fe032d6865ee25d63dd9a027c2ad47c410836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f84eeb107af7ef09c5458a0381627fa0a6677011103f53af0ca218aed92255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea40c48c81ebe35b3d9bdd59985775ac3f8cb7983077a2ccd4de01a63af7c182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a49608452fe6cde33e64392a2c1618879cbb3745f0685d54f5cce67f8924339`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source renders an unzoned address with its requested length and a marker for an invalid prefix. Restoring a stripped zone failed two control rows. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `4ada304905361745bbc1b533597ba4e488d54ded63c97b40db9a85b0d706689d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
