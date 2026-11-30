# Independent review of `net/netip.Prefix.AppendText`

**Verdict: FAITHFUL**

Reviewed author commit `33799c2` against pinned Go 1.27.0 `src/net/netip/netip.go`. Prefixes strip IPv6 zones, preserve host bits, and write the decimal prefix length. Native checks record destination alias, nilness, and the original bytes written before a later stage grows the allocation.

Seven literal fixtures passed against native Go and compiled Lean. Treating the append as a single atomic chunk changed 2 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/netip/port-prefix-text/review` from the repository root. The program checks the exact rejection count for each declaration.

Author evidence passed 6,296 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Scope covers reachable public values and feasible append buffers. Exact capacity after growth remains outside scope.
Evidence SHA-256: `a820cc33788086eeb1559d36c44df8afbe15aeb90f462c1f0dbddd2c27859019`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7ee19c33058dc7e489166b82b907fc7c8a1d081d73560b2df18fa90aacecf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a3a94d8290535cd77001492f667cc9d88b46f2198589b8acf64f9b4f54be83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3fcd7947f2fb97fbbd97090b7a6b88a5d5f9cfeaa6a03445ad4d85367a1907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a505d95e467a45089acace702b37445ae5247f5bd3842a7acdbf6a8403bd93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `772df7c36bd15e2a778b9482128a5e63f699f48c1836906fdaa8fd8b7e6d0b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baef4b487615f08ee379acfc9e95ee7ff824761b1d2de801b90084202f27f501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ceb3c9c897903ebf183a2060ed53f7b043ccb6432dd5348f1e11a87966f992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `175b2eef08bc89d282ba37ca0ba70bf6a890fee156c2b1140da64cc24a82916e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3e8a53dd1bec621ef94e0b76a0dd257b5a0ef1a9848bc691113195e31f7d41d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed60cb47ff28726f6c008eff57e4ea35a5a1ef5de611082a6a3dd21a8aad6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2784c3d79fbb08abd1cebd9117683d9ef9585068989b30ddc997d851b8fe1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a052797b371a32a6de1cfb6fd6c49082015067cf108aa137597564a8f224b8f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6d7ca0bf6dfa42fe590bcdb67f089a6ec6318ffa1e0d82aa50dcce01004420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4d5a68502b81a14f26020e1207b19616dbbb7e66a469f55d496b19d891258d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66b67ea69e9b1e7fd2fb9f48d6ef6dd385a5913d0453ffe1248ffc85397188f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de82c88416477c8a6bcd34c90db7ca9adebd74895f01e76894becfd51c1b715f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c6bccb99489b32d3a023b5c3f59dd1dc31b1fe1d7467f7e9de4d7c7ae9a938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db34c5d7dfb16fc47820fadd826fb7cb349c40eb020b2970fff8fda2db12d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cfc54990bab9fa462adb366e2451fd475200b74041ccbcd040ffa9e3f24f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902eecb04b7fe66680bb8f97794de4a2fd9b92d4bbe2cb99f0f0c7c23ce47202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb809f720df3efe3c24d31bac95a7cacae1f417e098edd2619aa8bc3be85fa0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3010d45280966ae53ddf46fe37713b890cce9bc15bdf632fc1665f404af77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138ad6d0eb4c5e151ac62061306cb28b81d240c6bb284f8c7c27d7464b4e2d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7e8cb4fb9e6327fa4c863f8d78fdb644f7577ddc7b731d6bbec126be61dd44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddb3f4a7e5cd9e95d10736624b651c3d59c550d4b97b2b034660025c8388d1c`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source delegates to AppendTo with nil error. Treating output as one atomic write failed two controls. The differential replay agreed on 6,296 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `3e2e1d7ebfc3f6b7e388185ec43219db0e1e38b8ec5f3baefda71802a0d48eac`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
