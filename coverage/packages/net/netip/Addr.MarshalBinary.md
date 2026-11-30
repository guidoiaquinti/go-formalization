# Independent review of `net/netip.Addr.MarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `9610bd036c93a2f74d02df01577ef6d7ff3a06523a756d5b9e606f814c8dcd0e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00797142ec5722d9c26d98c16e3cae5c248818b4d19249e6f7248d2bb9a873bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba5f196509bf08cd12708c05a7d118a38a46fa10b8ffd4083594395e97185bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ffb3c6e3a82ea7068e0e29dfab0b5a088e24e9ec08fe52fc970bd7347a6cbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95149c09fd374b0311a4a238de9702115ed5ba8d0f1d11d207d6f298cac082b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7bb2e84f730979ca38675e4ad8c7d934e9d98a6cbff9c2e81be45a4686f7313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f456c7dda3a999ea22063bb4e3ea561b012d526c784139edaf9143c53863e0b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9001a6c2309aabc3d577b835f045d039a3f5b43f1e4b73e0cc12ee3d4e08e9c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdc00bab648cc28708500fe0fc3eb1385ec3f6b6448b0e0fd365fc011d3c496f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573ffaf67d98d38d3a9efb8b008b0e829953cce308b78c9867473f978e3c4c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeafa21852a8306c518851374520c88a498c1d4aecfe21ca1410e601da919959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e808b7ba5c8ee43146c30e117e995f91ed7259888a70e7c6ac304f7da375ef6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88bbdecabaafd97efeb8467f3d09b269a90a49fff6348e3dabba4b3c89e1e919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b6bd5c56435111478353e06d945e6709ab17f009b80cac1fa8886469500ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a8db02a87a553c14e8cc02a441a29500f40d787d94eacdcf60d326f1d53c780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09746ad22c1f6b2a5fbf02648f6b096f96ce60021283f5470aeb997746c9231c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1717f0cbd242a99312be1c0c629bbac0411af537cd8498fa20eddf9cb4c6c8eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a17194047a4833975b5b1e4f8114438eb8cf99d4c59026326e6a64f7a8a45459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf96262a1d967a2d3543d3a2a926ad72e991c5d5f8887dacf5db8460884449c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf4dec2944df6bf2431339d3c9b4ceb38926201bbe5da3a857852e30500b6f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729ec826bf21b1531a6a616fe637cb2666fd27d580115644f7e310f9278274ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7664909fb6c832c0881de1a671badd38c67c569d5756695ede3e023c76dd694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eca46192fc5c2240d935d797273f7cb13ae6ddaa52efaafcb477eda48b9b180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fee73fc0978e3657b5a53f87bb2e3c33d78a67a9a6eadeeb64950b628ab2d24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4158a3dd0c4e540af7e3705e51423bc7cb3117a509d2bfc1a5bb2286f460ce9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072748324c4dfb11cc29eea5ff9c34a5ccc6aa7abb82a0b831c8b0756a7589b3`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. The source allocates a nonnil exact-capacity buffer and appends network-order address words followed by raw zone bytes. Native checks distinguish empty marshal output from a zero-address nil append.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source reserves precisely the address wire size before delegating. The fixture checks the literal network-order wire bytes and distinguishable nonnil zero-length result. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `b637dc0a4744b86625447eadca9499d99032f120cf98055679292b9e9caa7869`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
