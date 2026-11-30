# Independent review of `net/netip.Prefix.Masked`

**Verdict: FAITHFUL**

Evidence SHA-256: `142d104ee9c21d2ba54fa0a041d64a69882dbf8d682e98e286f5ef495efdee3c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87e2e94af7fcbf7500b1affac77a5733ea47d1d8daf868f6dcba737e8fd44275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e2db7456a84cf563c958cf46cf9e0aec7cce90f4ef9f3389926d251be72616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9c64e06af1b0ff14df4e41cef5a58d56f2c0968f17df40b30b23ae5fce665d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc37999c9652b4db191cb4db571461e10fb7138829fc329fdbf7a1c8230d39fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad79de6b2331d3127e637cddf677f621bc8e73d0fd97e80b07eca4dfab0db427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0aa084b125881011efae2a0f47b7fad3f95170dc8e2bca44bc4c9ed1296e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7079fd5cfa6085a149d73fead7dfc5b7f89ef22974aa4ccc3c922552fd3b8da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a752c649e28ff3b9aff0523fde54a82336347eb7b77543d0cd41247bd6a817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9aafd5721a6598a9f726d1e9b5287639867a5ec4ece446cd7ca555f664b1625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `505103d3fc30b398a0e665405ec92c61f70750d170d3053f8c80a94b42037acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf15d03c503679482d8d5acb14f282604c4d0f76026b03e2cdd3a60070c20de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef0c14c784aa50b6840d7ace79c04f93092289cea62e827427ec32f5f8bb1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1c396fc2b0c3871c7f33418659e3268286f0757c14078076cd11546050c5e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554653eb1d7b6042e4af526900ddea4878ed6860f0c2f0445664421aac6273a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d645c8e032070bc9ea292b171599c91942067d8a18a89975e2821031bd11f7ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a180dd73d1b63fd8f599cbdce51fd733e6e57d0be22c3b75632fc59da77d3d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2829302cc190b4b106751175e7b3ccc4fd257c69d5273f4f239d34592e2194c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72768f2b3298f70acff2d485cdd7d67bb4070ca4f93e739acdfcbb0aa719c8d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1999eee0f6c5896b08be2c455c08fbcb63fa1d9ac9c8c775f6c209ad30feca5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a689203927f84b5d7cfaccbe767ee730d9fdb7ff9ec2fdfd13bc519e2c34b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe340c3563929bc72919944fedbf4ac0a5e871f2589caedeb08b9b32492c531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d476245259d7bc6571b93b756fc03750adb50088cf20ed770012316a49769954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47bf785c0d4e83bb50f6b688076242926e2e37725ff3b65dbf0d06e8cdd61de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d880657ba3db3fc6a2cf049bfba2c192888bcfa629f78472e5ec961a222ba47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `689a0ddc1cd7461b64b12ca8a1028d98d429981ce1765b2d23edcfd565180106`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. The method returns the canonical masked address for a valid prefix and the zero Prefix for an invalid length.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source obtains a new prefix from the stored address and length, producing zero on error. The control checks both host-bit removal and the zero result for invalid length. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `36739d7d4c95711b8b49e7d203eff898b28a514ea6a7618f8ee20ce16b079f02`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
