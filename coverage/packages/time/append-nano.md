# Independent review of `time.appendNano`

**Verdict: FAITHFUL**

Reviewed author commit `27cc721` against Go 1.27.0 `src/time/format.go`. Writes the separator and nine zero-padded digits before reducing returned length. Trimming can remove the complete visible fractional suffix while the original backing retains the writes. Fixed zero precision retains the separator, while trim mode can return early without touching the backing. The standalone native replay also checks the pinned trim-code constant.

Pinned Go and Lean matched 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal rows passed and the controls rejected four altered outcomes. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/format-append/review` after building `godiff-time-format-append`.

Backings use valid append slice geometry; native checks original bytes through capacity. Allocator-selected capacity and pointer identity for zero-capacity slices remain outside scope. Nanosecond values range through 999,999,999.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatAppend.lean) · [Comparison](../../../difftest/time/format-append/check.go)

Evidence SHA-256: `ab8e8dc7b92c70139f16f537f07277cd35c3fb21ea9c0d2ed701ceb4dd362d75`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e704a21a57685d87deb9f0ec861e6edbcaec3d9f0d61ad432050c0ea16c6471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad6e7d3240614112bdef289e9cc65d4fa3c0c9c10c298f9d3d6f43da69e67d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04324b6a96441658935f1aa4db79ceb4adb676a607f52b5f62f135fd29a464c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6f60a3fdb482c090c4b5072d41580759edae59ddd34d53526fb791fbd322d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee22dc2a54b057b2276360ef847aa821ba5889ce012aa6f0905db16616064534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c571b26f31876ede0cc4da16f8fe55064d4e5e7afb4e5ab70ff1bb82f9e6c5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573457eff65f16e4dbb4985e37a3cd8b4b202f8b7c62510358a0de94b24b2618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd6fe88139fd36edfd7762d078d8673cf339947f82c69cfa4b8c8b7ed3c85708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc5b7c2fe14716564631aac0c23b6ec362319e443e10b4bd6a952bfefbf7836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf97ec486dc392d1fa9e4725450e79827bb6f8c41686a2c417edcc364f919a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `589e31eaa3daec53a420e074169f91866bd6b51668cb762f4605d8c2d44e6ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22f49b32adb47abb193b9e8d4ddee3b94b9d41a2fd2f1d3c2aef8c78f67c539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f9f24af20a34607931c6bec5c11ab81c2f6d3bbb1e950204cfc8501ed801f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba5a738a7e580d26130edd12313be0c20ed1781924c67fd3eeba0a46814a6f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1edc1b07e0299cc59720c2b6348e7edeca0a63deff4c45e92126ca6a67f761b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf46a0c0b699cbb2ab898427fe18b033e45a89233c9dd8153642fb2022f4ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f52db65d481b3e885ca87a01b27fabbc8749cf6fb8559a53707ca6b5f7f7eec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd83de1bbd46707329f037639ce88d9acad9fe27c4f386344c866c7b300b7d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1078bf3d6aa185aae367177fa05026e500e5dab51f1a7b82ef54884e994d43ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a787bac9ff501ad8cb33bf758c5bd02a983ddf1233add0490679ba2d0ab0979a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0095b9b01f022f84ee1ba8c46dfee0f8da1692513afe9ce833871db36895d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3305847b6aff37ab1d0807e632bdc3e8eb74d0088bb6fa066c53be4d945da9b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The implementation writes separator and all nine digits before applying precision and trimming. Fixed controls reject leaving out writes beyond the shortened visible result and failing to trim an existing trailing separator. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e63487f666ac3e9b06745ea14e6b018447377a907f14342f37a645e00176c722`.
