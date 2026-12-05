# Independent review of `time.Time.setMono`

**Verdict: FAITHFUL**

Reviewed author commit `b70dd68` against Go 1.27.0 `src/time/time.go`. Already marked times replace only ext. At in-range extended seconds the source ORs the packed marker and seconds into wall, preserving raw spare bits. Out-of-range extended values leave the whole state unchanged. The test detects replacing the old wall bits on one literal case.

Pinned Go and Lean matched 4,860 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal rows matched both. A location-clearing mutation failed on six rows. Native checks preserve the exact pointer, including nil and distinct locations with identical names and offsets. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/clock-mutation/review` after building `godiff-time-clock-mutation`.

The scope covers raw wall, ext and argument words on nonnil receivers. Lean uses a location identity token.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockMutation.lean) · [Comparison](../../../difftest/time/clock-mutation/check.go)

Evidence SHA-256: `ae7e394fb217d2a93b88ffa08d0c725ddcc668e1ee2d09ad8fcddc961707b048`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2733d82c6ebb2578dc82f3db1733c53d908d87e05b637e40f0cd46a99746315f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cdf38ed4fd11d800cb62089bcd3d49b56528c378a242129488160a55f2085e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b332673c4c812b5f926a09495b3af70e3199ea536c660b8b65b810a806a7e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc52fc9ba9190f774f036dda8e48aef2cace177b26a3daa8d114bb737fff56b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ab4c3954abcb6d886e400569451e4bd75effcd8eca6f5131e345314c5ffac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bdc7c18a5cd024d59f3e3e4a93d34f27b678b175b7c0bcc308bc5314b1990ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce15d6c59d600972fd7bc765f29cf6f6747802be60fa9c90bfce9eb9207933b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a95a24f7abbfa43ad024cf4cb5f7ff37e5b511379df67416af06948d2e13130e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb548cfc6a6ebf2a6e7e56f2c0e3678142a980b3e44ce909f0f910a70d12ea0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0a3243bd5b8a2ab9ed7e9a15a75268a9544a168ff51ce5a1a79bf00b841545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1381d999a2ca640cb62535fd89288c360e7b5f0ddf74f4a171364c844cebafb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4efbcf84b3e622cbb929345b59deba421e0f38f0c35a03e085ca05d32dc32e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c5c068d0e7d4c9d35c109aa821043c74d9cfd7efc586d1de62904d8f759f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7de6c02c92d993efd3b4160c2a1824ad8139f558e1f2a68386d4481eb0c1808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b89f1bd33cda68b15802c1178c9bd6ce60e62974a03734e6462581787d58e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09342ef157e7a14195d3052a7dc513090de601dfb9128698497fc4d14596a586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff0cf167e92cfb1118f40ad3b4cac96e8f1a883f696be098cec83a243e34ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d56f4adaec8c0b881cf23cc8c50b554a5e0051fb46baf05e92ac694acd809f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd3057f3423d17cff6697366cf7805735596907a8b83f956dbbb224f4aebfac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e25271207afe4f5cfff5c967ba4f25dcaeed08f6b924a41469583558a90fba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69b949767246c551f2efb17e810ec79320b230a18006a91b5a922dd2ecdf5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0852bc5c1002186920def2ef212d9246726da5dca39ca1bee34ecbeb8cb75afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9da1c632797e3963ddb40a57f4317964dad64207166d8c01ca02f2190a2b904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb661babb995b0e6afb567f020b5de0c607311b11791fb06fe15d6b56f62427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe371438ffb4cb9f1627263ca021631a3796a94a10a14b9557faade7ee740e6`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The setter preserves unmarked reserved bits by OR when the extended second is in range and refuses out-of-range input. The control rejects replacing the raw wall word and checks location retention. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,860 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b7c886a88ded83b4e03991841c82e57b3664f0068724167d9ffe38b8010892e1`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
