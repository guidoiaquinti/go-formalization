# Independent review of `archive/zip.unixModeToFileMode`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:390`. Maps Unix file types to Go mode bits and preserves permissions and special bits. Unrecognized types contribute no type bits. The property checks preservation of all nine permission bits.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected leaking raw Unix type bits into the output in 1 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `ba045b1000fdef7805e4847e11490c776982b42b55cf4f63967dc3a3f8078da0`

The direct comparison tests independent translation of permissions, type and special bits and exact treatment of unrecognized type codes.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `665541cae5c78ab27b990e3d458cd56650d627e38c99a890daad2c8e08cfd7a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `779e2173fd310a3ef07541ea61e98d0a19a35d037a64ad3ce9831bed52cdffab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cbc17659d11216255b8021dd4d74db93895771878c07e49236dabc097ba5795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b069b403417cc8b7543fe0dca40ed0c8ebf0fc2dd32395a8e49d4950a0b004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de0253094d7105bf704178ea8ee9a11d2ae47853370cfe2742e8fae9610ea57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3947acb1935975e897ca3da44502ff2548aebbdbbb3272b10d3f5ae1172e363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bf5f80157aece996ed1e4d053cb982a7c6c4de1d8a70b07bb7ad6882eec855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1246d65b93a24cadbdcb3abea90d22e9e0b34700cfe23eefc35bf08f0a5b09ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b45c260f312005247a190afe6d31d56230ae8c29841a043f580fb4d464781de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d59409083c1f03bbdb335bea49aac1018d3c95cfb42d03a5ff4e8771707a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee317b06617881d172a74ff0f1c0307c911d1cb303f894fa74f7cbbe7412ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d056ec407551904beb4237f5739f4ac9a7494ba5399e64f4dac566f5465eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3686cf5b15102c4079d3cea3aafc576b87877e41c318d7965cc6b9cb6e5f8518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bd2fb618d583d080a194fde59cd3058c21879e934d1b3135bfdffffcd7d7086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16766d7085e11cfca286b41734c349be3723660e95d2d6b1512ea9769ca1b2e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a776ee0ef6d688e0138b70a67f8be4c906be1ea63091ec04a27d1dcaafc043e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a6f35be3d45de023cfc60dca2e7806ebb7dd43f98aa69d325f6a002d9bc6e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7265e18eacfac19283a38498e7518e1d9767e6b899013786d98a86ba0ec783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd72f40a70996655604ec14c339a88fbe30ddc8bfd9c9f1d73e174ba0eecbdbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daaace77cd9b073a585d8bd93a01745eb8ed3d432ab437af70a546e2418e2f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c42f8714b6e120b2ca418e60a2800c6552fee75d8b91a6be0bc2dbfd4eb6200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93444a652265ae001d1419d1505a9461f2b8a9ac51833428163f44bc4239c521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6909e36cc2803ab24fed02e29565bf4d2469252e02065b8392e3505bd026676b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d3dd8c46848ef4e1782be4ed598376545854f1da5ef8a4c5a3105df0a762ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2532195098b5c0753ce5cbf3429e8a5865aaeb56c027ba82a789952a18265e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d26f1813e3a30db5670b204af99c6250721f902fac0b2b4c4617dc3bb2f75c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
