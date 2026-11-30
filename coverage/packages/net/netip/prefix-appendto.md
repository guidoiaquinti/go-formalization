# Independent review of `net/netip.Prefix.AppendTo`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Prefixes strip IPv6 zones, preserve host bits, and write the decimal prefix length. Native checks record destination alias, nilness, and the original bytes written before a later stage grows the allocation.

Seven literal fixtures passed against native Go and compiled Lean. Treating the append as a single atomic chunk changed 2 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `f2caa60acfb806a8714c6ce49c8ab1d8569edd64559bebca354e8fafe67632da`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc8b252f203d64273ced9c8193ab7e1edfb889b2d2afa34596f178bc12ede86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091aabc12cd124dca02eb004060c605741505208c46a0683b009804bea86a555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `decea3c42bce440b442d81246afac3bc487e9663e9c448f0970dd62659e2de66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e32046d054eb61d6ab96da6e4200abef973ac7bdc79123bb746f018b2ad3313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58354db38b6c1eacfe30a27a9d2411ca7f5af06e13a6a8c122d6305fd4986f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e6f74549abdef058488d575a1828c3393bde47b63710d87f0e9ebd6bbeec0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8dd1225e2d30a0dfc3a2e301d8588a6e0b50c860262ec173d209ff3076b97c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa2fd0cf6589fafcbbf4472d859a6494adc809513b6a533a72366fe5fc38409`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b221d403a5167aa6876bfca8f61080e82dec05a9ce417955709fef110d2bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cffeca4b012f7e1241d91d5c78ea093e3b05180da992e3f4e23c90fc7778f995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b17383cafeed9d0756dd1b9f9d30d88dd9cf6da2943fe54bfde12b245f2bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406340fd216c2b3d8c36567e1b61efedaccbccd6c8e1b1b0befc59fcb8980cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c87d792b0e3a734e2507271b1e43f6c03cebbdceb3ad017285b8f038bd14bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266d26f730c7d75ecf45617d4db38a6fec7927a6a77a7d36a9612417603b5c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4502517f38e30e3eb81d1d9ceae7af24f18dde72dd46b295613119f9b6c764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8033fa8002aa31c497b841e9fc4ce9376ea92666a307848dbaf5dd76c4e7828d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4acf35e0dc3ee1e168ec6531e44533e6ede70fce4be16cb32c4f0d971dd2613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da0642ae976f83c6faeb9302f311c128ac770e3d273b144e73cd88f1394cc7a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e056333f4be4dc9fa0159627ea90c0ec2970985f963903610e69246d707620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcecf7fe29bbdc9e94149ce046db3ee0f553d9b7e37442dc2f046f3128d9b559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d76a3e4aa9141151ae3c2bdac33b1f9156d348c2386bac6f9bbda4a1161e725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9fbffae385d352651df76130d3d1847457487446710f60c1f952918b588a886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5993aa4b49d84fb0c4f5bd26e75fadf243a9656f69f78f59888205d0fd0be2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d62c99f739a19f9710458ae07dee9382d1e26852f050c2bb1854c4c878e6c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fee5b936aed0b5ad181a712c54862e4a5590fafa74106449d6dff2bb9167bec`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends address, slash and decimal width in separate stages. Treating output as one atomic write failed two controls. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `2a15a8f4d87c335c93adb281ddabc90d17a58e647ab24815b4cf77f50dee0932`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
