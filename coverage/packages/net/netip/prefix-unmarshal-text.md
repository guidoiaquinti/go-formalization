# Independent review of `net/netip.Prefix.UnmarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Clears existing state on parse failure and with successful empty input. A successful nonempty input stores the original address and prefix length. The control detects returning a parse failure on empty input.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `f7a9da4c3a9bfd06d8b044d238acadc0d0fac37d8320211943097204d1aaa8d0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45baaf0b2d58df61b96f88050691e79f2f90606768a6ff0f4ee9e152766f7ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6722350635a60daf74b82bf9e14e23632767522f367e01f08dfcb42bed0a25f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce7caecaf37336c1bc41a360a06355cb72c441a602c770f04b185147fbcbe3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32e9a5ee759ff305c0c7a9ac16852e9b9092b523cace35c4a3b4127f07eae65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7495a4d316d8009cf38169c11b6b596c2e92708548b0ea91b206e053758b2b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f70ccc4bcd009bd70e40950adf6460c19865e4bcd6ccc25196bda41c37c468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1409b1b2a579f2c83c0669b08b96a7daab8a4f21aae578aa33fffffb6925f844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eff50be35697e486ed476ea5b7ddea50638061a7143b21e841f718d1b9339786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `821a99438bede5bcdfa4b58c5ece20c70b6fadf3edb5466dc456a4404b22ffe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4475aa5a43be2278a5dcbddf741667923c1dd7975661433e7969ed14f9de25f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448bfdc8ade54f7611158493248c6b865f0765981c81e6ecee4712caedb48bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dac59f6d8179da58d1de8e07cd0d08fcb6cca2213e3bf4939355b8f0fad0aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c98b71bedce8dff2abbe06de84463edce1896427b56efa2f1381e829b1d5847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13718c7d92bb10998dcab6ab657e398f3ea5998d50aa8beb10845f4bc8a9d413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d17632606e7cc7547857db6b53c277063316bf991c91708a848c181f746912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6760ae9425e012c76d9bd0f7678422faf7832fa7d13905c32274aa8c2991e2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdf0fe195dd270126c090aaf0ca64e43d5fe347f82e6d1e7c7476f3c75359df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e2e707dfa72ea214e898d04fb2351b8a8b5d9b970964e7865ea97dc51a74304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e37cfe321e22e6651be741b4be94c986f422db023b8e767d5711ea6c9a37690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6f9fdbe9df5b6ab8edf8f8b915f5592523d949968b6d11ce8597e44e23eb21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7563e7f9db2f8fce7252e8f7aaf0054c67eb2a3bcdde63d73f0c1da2731403d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7b4447956d519a886e7cabc818e8ed1e0a3bcd780f02cdaa6b3b4a9e9d40fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fce301eaa8c784c07c609ec038b158e901eeb30fcd1eac73a17940e238047b38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2d01f155697d2677e8c31cb3627d08858fff1ebcc51bad278d3823a5bd4e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3a305354966ccab97ac0460ba96b9a2928a9a030654879cd1e7abd65dbca75`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source clears on empty input and parser errors, replacing the receiver on success. Preserving the old receiver on error failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `512bfb6f4d32008e375eb54fe45da1ca974e320866fa46ffcf39eb4aa000134c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
