# Independent review of `net/netip.MustParseAddrPort`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Returns the exact endpoint on success or panics with the corresponding error category. The empty-input control rejects returning an ordinary failure instead of panicking.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `aad40b115ec6e62b91a31d9b9357e326d6c9edf54994473e6dab4366f53ad360`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c29b1931bb1094115d389b3bc654dd4555b03117ab5d24fc38d6d8d2844b73c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f5dc1ddc1aef79dbe5e0bd6b220a669ebf583c1c04143a58be1927310bdf141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4d24599c02a4c5cba14767be8af3964298f7a526a60b63267a49e41cb6b661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e79f34cef8f66d141c22af5f559bf014c5303f65813789c25853ee7b8eb73d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559eee299fde7fdc3b245df8b7e94b69fc4f966b04d7421c1b4bf2d6510e152a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d8e2fe13c471e0499a94a7f247208d9887b542d8a12557a4bdfcf111bc14066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568aca3004ffae868eec88e62995ad5373e39ccfd36850dc73891ea0115c1def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c7659c3c7955a214d1eb7b4c22cabbfa77522bcfc862d2963b095b7254a30f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1006db3c1c76f8595cbd86f253cf270bfd8c2b3341967d18b56db8e73e653a61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a6ab0daaefe53bcbeddedd713593699f0ea0083614862b1538d8929a2e996e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93360687ba09c70aa2a55578c66f186f8a1debf6dde0076bb82df09fcb5f5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054b133018d73dfa35fbd690426f0187826972ba38c0b7be1d89f69db85d092c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e58a7f376b2552fb8afa5d63f372fa46813e47d86eb202244c7624478e6f94ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8610b2962d67f451c5617c62ec1679d228349ccc64852c07c72e601a5d9eced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee7741dece3864e6f216927ba6b2fb4444ba853c9e7450d4d7ff692ea0293f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b09d62fba7c5f8c7bebb36080f1d25191f6dcbe7284e101991dfe0c91c10dd7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f524b261cc769eaa27c6290258e97ff1b3df26ec5b13eb1eca10e2eaa7b91c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616a0150c4c8ea465df59619e7edec81f93ef75421e93c397ee16645c3acc024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de4fcabfd25ebb57974ec7f4d11e48604c96ee3927c3c84f42616c5e098cd64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16793d43c697fd2805a5d20e7ebea9a55fb8f0d219bc473d7d5a6a7247cb21b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aedc99a65d1616aba36a77589f4e6ccd636e4c926ffe6814956c9bec1d6dbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4ac8c160cdc9907d8a137b19c5ece497e0c19e69f036d7b7303063f4f4c5ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53b8de4d5c92c7b869d8b724127ffbcb93ad2e0cc362beae0c25762caf591dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8421b48aefd284bbf65a04b73c9a8642d71224cdb0187ee802e68f119e8d50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32023fa95d0fcd99d3d0205deadec9a21625b7c734e1589a97c6855db310d3ea`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source panics on failed endpoint parsing. Returning the error without panic failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `0901840f99b97400cd6693439cc4929fc42daf4619cbfb48c7fa1920499a0b6e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
