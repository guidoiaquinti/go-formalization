# Independent review of `net/netip.Prefix.isZero`

**Verdict: FAITHFUL**

Evidence SHA-256: `0746b25a25e3ff7bd5e9d5eb1eca029d0fbdeed7331fca3f3698bee2f9d1c8a9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057ecef59b2bca225701028374db4792b82abe321142377f06ddb3076634740d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d53a7b3fe311b386828b71ca4eabb04a5c8d525465bbf1f9e9aa332341f2803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55cc85966af453172c594c4de74fe66e3169c545c3b06b13294e3eb8bd9285b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7621c80300a13ba624601c9d8877c36f78b25a6da3b44741a8ba80e9d6ecd67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fe20ca3a8b5553362865b05e980017d0995b043015268da063ae8d5efd16c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7edb1114fcf32fd99740a16a75d223c1c321d9feb64be94e0264758302e5eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4716fc54d2ae73bace002f883666a04cae8e47cff273fede05ebc9bbf4c150c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c0af18d16000a74f2e8237c419e908a00a20149b561427cd7333ac881892e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320ba9bb2a0af5d7cc9c0bd399bc9821d0c982a52b43e229165ea3981f9adb96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dde297c1804d903ece1746e8b62d99b29145d99df4a96c2ebce736cbbc3393e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d7670c673bf2791aa1c519976acfd5c4d76f1075b8afeae4ed26afae341ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c17754a14fb1deb311a39d518b29cf4fcb5ab5ee167db05b86c7ed186751d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbce4a7c966e7cdc98cc8f4555797e5c63b0a56a1365491562bc87dfc6c1c6ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e1f86098420416f1379f6a8c0ac24186faadbc8eeb659348195432084245156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f56c1d00d969070ec57415bb50d9ebd2dc3fc60e46c3e86758224029a1632cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0517888d266ee0edd9c667a76eee41d534606c196122f3644e2f8d92a3bb531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc95d385b02f5db0de0952d60f717ce767219c437992fe3d13ef0977b939d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7243fe2e7b522af5219cc0629bcf03a2c2d3a805f578ec7f1ff7f79d0f3375a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fce6675cc7b4cf71c5dd476b2605900a9c5936f8286e945195b9a82d05c9eda5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42abee2831547fa29b7a54a362cb941b0fccee46b3da79beaa0c5e7f04efce00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e13a82710db87e7c63e8fcdbba5923f87d722c9528f5414b56d64555dfc6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d7ab83974d3b4c6bf83ff4c956bef17a47b77c88b5376dca129a2dcfc0d63c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0749193c93623fda7de2e67a088605e98704ca8e644163c76ebbf5485ddf47b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed202dd59dea39738c487a3ef27fe991b13af4bdc2118f545bc7a60e451cd287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309019cf2b8803aa54cd5ccd045fecc5d5d688a8f44b5ea2af4c9e81e04af7ee`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. The entirety of the Prefix value participates in zero testing. An invalid length can coexist with a retained address and therefore yield false.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source compares every stored field with the zero Prefix. Treating a nonzero invalid prefix as zero failed the control. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `f4a7be9b705c6f30d897c8010080d4dafe4855671b6d227a7f781ecacf155cfa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
