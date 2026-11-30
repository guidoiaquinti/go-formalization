# Independent review of `net/netip.Prefix.Compare`

**Verdict: FAITHFUL**

Evidence SHA-256: `a09024559143dac5b4f393f7ae63fbb87c3b8211dac42abce865a0af1ec491a8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e9a51d8ae8eba2f3b5ef910ba9c97dd9b46bbc02ec43b14c45b002fb0530788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20eb2704b09f74b56f2381103a9a0495537206c6454955e62224558873f2e1fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ade082624faa74c33bfd4739fe2ec24fefec516ffc1da4ef703ce3393e37ac88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c7882a9d984298a2e8e3d9b18203aa9e2e85825214acb4a545ef30649f3ae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a182d0014bada700acbda481dce77cbb842fbf261108cf85d2c278e205961e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3a77329e6b3987c642f2411770a07541f8e5234f9065a6b294effbc1d36df5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `051c6c28a58ed17cf75b1491b611e9f40cd41d3f3fdd4e06d7d9ebccfe528dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acb93d24d5500eb2ced4e0e97263264e3ce2f2e554b5458b6ce55d81c529852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44b3a391d752014df4b084121ff13b9bdf449cc2f4d14034a3cd00eed38ad25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a2e75165c0f2f8a66d86c6b4435da60a7d51ef30303544fa624f3f91f0a0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53a160d0a855b88e5cf23244aea2df8dabc362064ea48f741a4038d3d72c82d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7385fdd1fa9da0288cd03265dccd0b96c6bc9da481e8603780ace31d696fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc587dcdf8bf0b8a641e6666596dd7d033949e6cc9cb621e2db798848d214fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d019a1037a2e5e96fb2d3935b9efd5851d7d8ee866f6bf9b01407df907a16350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dc157c82ac16041e98d33d4f3fd49d0428c4632762da9a7f121676804f026d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a571493b408f86a2d8533615c658edc57b90d7199ed3194d60120c5f6d97fa36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21fe6b58ac3fca34cd4e4bc4cbc367013eaaac837333bb1bcf689d83158dffa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da663c9992a2be498565e1224a880999d33ec4463a9d227cff7ad29c2ceafb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3923aad907ede47fa8628d811e22a42b197300aa993378b57793ef8fa9f79683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9848b77a3a9bd620bb6653407626f8f6c2e4d7ced1c2adf82c13b9e0bfcd585c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9ac2ed73d06221ec847d9ac2e9cc06e9eb964533d62dd3f971c330928e6bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e185e9e0a34a222c421f7a6e3c3b464760287435ac77f6d6b102d82e1e54654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3061e14e5e14617015cfa4fea25801397d70482849e6b52dbad2916db78de7b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b41e83fbfbb2f074efaad38e19a8b310a2aad8afb4909a2d47d95e7be3e355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9994b5c16114cf1a868206fe01c69fb8b25e1fe09b5201546e5070626630d732`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. The comparison orders masked address, then prefix length, then retained unmasked address. Distinct host bits can break a tie between two equivalent networks.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source sorts by masked address, decoded length and original address in that order. Omitting the final tiebreak changed the control with different host bits. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `d85038e44f8a6670f68456bf94da14ad3c8523a688bd5cd44108c4a79cc27555`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
