# Independent review of `net/netip.uint128.or`

**Verdict: FAITHFUL**

Evidence SHA-256: `8af7f31413956897e82ad6b00f62924488fc246e0a609930884bc04faec08fde`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c81b458952db0d3e397bb88e38b59577ff5e4154d436c6c19d91f5a9cd8eb14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e83ad8693eeacb7999c743486ce66c3978916d72aef1a250c693dcb8cf5bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1197d0f334571af4ef0f9f25695ac1bedea84760a8fa058ceaae14fb8d45b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c59e4e258b6255373d1a79dfd95db6bdeb4b9fc23276e68a59eacaa1ac1f1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9d73b63fdde1b99703cd1a0fb01ea98fe974c3713c9448de5bf058525bd7706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31ee40e3101bf334be030e9feaaa3b8b5c844726eb543e4f005fd207dd38b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99fe46145987eb71afce15b1a3460d619c762851a9160d758e13e34e0c207651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db23269c51055d91737f572eef770ce0f9117dcf909bb1609b23273d5c0a4249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa69029df6ba4eea85cce647d5ae4522d8984fbb38c11774985e2f9de7a3a65f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `009a54d1badfb39d7ac1619b629c5989a19f9a123bdb45f0645c88db3e99f5cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f5ece8c35813b34f6d33482c81b0a5b6d207b9a1ac588c15c2ac8f5d716e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6a3aad9a39ff655078650045e334961fd4a0ad997eadb2b049aa9b88f9da07f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d919bf001092fb5129e001a85b44c2fd07f1698c87d4ec5e51c1cad464c82d91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7627a93eb74032552c38abcd5fb741d35f5e7e0608d901dc09a9d8ce0496a94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e647505bb4432884ba81d3da1f281ee02fc309b30506f9819cc71c7516a1d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b488e06a64e1afd7e3fc11dd115f6188d50c2695c3e3c71c0208ab836223c4e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86be83757e5a3e429ab4d351d93ea5aa2b0bdd5930f6b1c16246bd96c96f700c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b76d8b1d62f486da6b6e3bf62ee8e923f2a508e7f9288f6ac43d8b616e61f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f43838ff2fe295ff55e3f5167f82ac014a889c69647badc033157376d360233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f9a59144290cc0b9d6aa837e06076232d70f4fcebd14e68c925c76713ea6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f047dd13231e124366e3e9682dacd9492bdb5303e1a72edfc1ea2b0e9e8bef2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99df6164925f8c6def1b691ce4059bdd8d6deae17804ede774140b7089e75793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5742b8edcda763261031c7df0ce73c299aa80d4cfeaec51728bd7483287e63b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c80234365528f00cf5e7360a68781add45f1cd7376d1a272fa62ee6a34532c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd64447b8dda8ef331186d55d227908818b80ce49f3efe2388e3504ae2ded4b5`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. OR is applied to corresponding limbs. Overlapping one bits in the high limb reject accidental XOR.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. Both source limbs use inclusive OR. Substituting exclusive OR failed the control where high-word bits overlap. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `71acd60ea7dca5606312d612293b17c39fd94ea0a8148838132b47435fd3cc2f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
