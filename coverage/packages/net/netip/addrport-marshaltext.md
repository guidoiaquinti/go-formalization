# Independent review of `net/netip.AddrPort.MarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Addresses keep raw zones and bracket the IPv6 form. Ports use unpadded unsigned decimal. MarshalText returns a nonnil empty byte slice for a zero address even with a nonzero port.

Seven literal fixtures passed against native Go and compiled Lean. Emitting the invalid marker for a zero-input marshal changed 2 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `ce88ca7b2ab28b134ad5924640a8e1a74b224e87f4427d3ccdf1f1120e30a58c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3af6405b030d0d8e3f465ddc8deb094798763b697624b8bf357cdefca19c885e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045e0c55222540b7e4188cc2c8d09bdaf5d827aa44a16c1cd78ad74e0686b45a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be831133cc10d79682789216cc5b44013661109506c25fb7b7a4a9e5ed860d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654240b00b322be11984f372561e1adb03d391e7c37ea187b01de3412c60b474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d9de74a8d482f62d6b2f69805c123c2cda5a26e1866f82124b3f6a1c834818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c641026b6469b8233812733d949d412f784474dca849b2579ff0fe237ded0ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91ff04bfb2631689497b25ec6aaaede4211508411d9365d2272730ed8848feff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac01e326df6ce72bace5f9c0275552d2b80ca169c155cdb7dd60c4a567ec7e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `589c1256c190747ccacaf3ea06adcff398e7b06d43e8aca3bb3066084b98498d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e168ac0a14d44dc4c2ebd0e13c564ba341b3e1840c35947ad6caceb023e8cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c356a6368e93ff1453d5ef45236e3becf54da873b92178e44072dea4b5430efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93bd7cab95f69ceb73535d7c5bdb8b65a8baf400f4eda467bd422bd6031e061a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2742041dd1976ecc9bc0dbf677fb2ed2a7669c29154224f8aa71ae666185abb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfeaeb513b368a33b3ecf73a17ca0f7eb70291d009e191d3190df77a27985987`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1274a62b7aa9fd3692cc43f2bde63e69cb90e0412df94d230efc133e33222249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095a2b0d6526d299ae29d9482aa21af5135df29d8d1aa30c67cd28cbc2602d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78152f950a4752830db44453ca858171fde26a027ab7b4fe160145986529e4c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9f1081e593f129d7d2980fd5efd547ec9ff17ac8cb73e707b2ca7920fe5517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c8ad8cda11509db4a6b3cd6b17e3fec83ea4105e47f9cc753858283c3401cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a10021a675f3ff4c0cc680477f1a475f6e0fb0405ad7dcc57299ee9c5c0a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a87ed199d67d084b045b87d9cbce85b67a29b988d02c07a95c918a8f167eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926789812538138cde4201a0c20af892a85d81b0a720ff71a05585c38f13f9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae81d4baddeb158ef01bbf194089b36637eab4ef2f303bc0dd329a5f90e7cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f2db52541fcfdeeeebd61d5c912d70ee334201e6d878ed24a175678a523db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40543d07569d86aa2398004feb2dec72b9b0ffef49bf85162e86156fcee1253`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source returns empty text for invalid input and the address-port text otherwise. Emitting the display marker failed two control rows. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5eb37161223cfb6f29017299f27b6fcfe8f2f579ddfdab94691893ec70f32f42`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
