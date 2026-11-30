# Independent review of `net/netip.AddrPort.String`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Addresses keep raw zones and bracket the IPv6 form. Ports use unpadded unsigned decimal. The string distinguishes an invalid value with an explicit marker.

Seven literal fixtures passed against native Go and compiled Lean. Omitting IPv6 brackets changed 3 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `b2069a4de7825abbac65a8cc2cf677ec423865aab33e678613776a2f3fdba4d6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db780862de80413a4a70865cbcce30d271f39556202b3dd4136f4640a41609ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f455fc3e7d498995cbfc4a2ee77eac500abc3cec057cdb721d42194d48dea248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27062a9206b15a5e89c5a28acecc43acaab92749705e39e8b0d614056c0c8ab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436d4ed01ecbfa55c12d6d7b28dfb7597c0d3cfa74bf0011c88ef2dca48b8616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50b732010aa607d59f0d956fcf9cd1638f8dcb2f5970a7a85342a3553758ef2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `defc345d488a06fc86227dbe275f99de2f537a5c364a91689566811964b5db4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8468e335d3352bb3020b88603f6ec8d13affc03b02c98a92b0a2d4fe2db785f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a492af1c5b9063a7ccd7259e281581985e675af07cbeeeb228268f2cf4259288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `248fdba16be62313499baed21678516f6a0b0c009c5ff61e8a36b8f97d7ff5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `190756138000b1ddc438b7c067937e32ed856e719983d547a9e87c1ddbe96cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee6bc58bf1d0937c748a0d18d43d132106a465420435604ba462aae3da40e0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ef20dc191dc660d5c07f2860099ebbf9120d0f7136779e0cd61172f90081a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50f8f49d8bd5b8405de3d2c717a3866dcdba755f599ad4f647900467a2ead1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247a3bde4b42d34738cbad45ba0ff86934315f4fdb005fe38b11c4065cee2eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb7684ed61382bdf59bb3b7b8ff408930f5853d4657323e3e793e8ec562d62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c47e240cc32768fb03b339b9760f9a7305b31e76ef818eda4581d02fc8744ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e195383c6db9cc49058de5357c2215fab5a0218f0b26f7f0c92a14caf40a1268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2930018b478b5727f5a9ff6848826d19d77e054fbfc5e686470e69b8ec9f0a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c930d3b73148a8c737ead629f2e64bee7837f639b25d5e1c36496f1713401e65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff69ecc774c6ec5a366e321dd1f12b64d198087e1110c460c4fd8d156065e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea694a46ed8a389d4408faf896ff2f0c1dc5cabd169864a8012074b457f3e635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0334003e4f2fba62ec9ae421160b124832db8c689bf94b94f4649b4a85c1dffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79eacc7a9a1a4a192d8e4de0f93a046250caf96b4b72561704f6e6b79314db67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aedcacf11cf2afdac2689f2911d808a1021b8d0616b5bc958283893acbbbf5d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29cfb182b12bef83bb42b5b5df14a5c2f987fbe352b7c4924c5f710d18719469`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source brackets IPv6, includes the decimal port, and uses display text for invalid input. Removing brackets failed three control rows. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `edbe7127e4e7896f03ee656ba63a1af4f0a2a368eefe86f962a006cfdce90494`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
