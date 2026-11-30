# Independent review of `net/netip.Prefix.MarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `49b84076b33720d4041fcf7120a309f3bc8e3bebec74d30831d8b4a5fb08ccff`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d90e0e55e74f50d411fd05ab22fdbfe9d35374163631e9a37707064848de0d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c5f2ddb987d55a420ac41788aa5756d0afa73d1d231d35859825a20e7aab43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a311a7cd063aaf08c1e53c16e099a4ebf03d7f452b9468142aced8116a05565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd3fa25cdec54287b86e259549f0e09bba1fe8854534e51fe5f48658f01462a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0db206cc434228a90941f411f0c80071be17e98a02323690b3221e89fc4f14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6adbda2e10a595991110fc9080d57896778662ac195618edea3b6733ce47eb18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6211e23cacd2d160b39ad98e3b8f806286f68ab344b05aa3e046819d68507906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb045e2401f9dc54671f42144e511042e7fb1fa04770a0b49e755f48e84fc326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13aca0f7a52a2ab793bd6d1579b59e8bb48998ff8fc990c0a3bad55700a61624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11d4c8d5ab2609fb04bf1a05d8d54d22ce1474aa80e8302a36504953b74c1ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc6012ed84b7cf3d4e2f1cf820c6aca46ae433f7a4be3f32f1796ccc945a336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c914975927475f614b91fe4ea53287575ededdb556a4f39ed81ccaa3fdb07ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70025114d57306364feb7e60e6a17431ba94a63d656f44317fc827072e93fa59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9470bc2977d6f92ba0065322e93ec79758f0543dc59869a7f937a7fc071c76e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc6760a2b870dfbef4660287a453b390c3dbddf9e8f715012b0fd3b309986e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `101ff920f388437e79fc2548b2d3a87c9d0e8ef166337b7dfb86e9d895840768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e561836174d0d80a72a7077b1d2964aa0fdc193cd4ce3a9751be172be27052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d397e104761fec4eabf635cc6d010eb47d46d42f27137abc39652e2a3c792ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d331f207506908aa7729fbc1e2ad752d296ea1d5d1f3be0b50cb1c4b595d3484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd98e9075ec76554e66c344de7fa7b6043c027485ccb954f865cb0962d31cf8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c441941418093c8bfe24f8c3aad3d4e5edf889a69a621fc941a7d4609b0ab549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b9da73a5ff3de68ef26bbf40bc6f83ad6bf5ff8136f5dcebc4ceb5c88d02b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cbfee6f455df7088a2bbb8081756d60061c3ac8716862fecd9e2f430872b4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fccd6e5ff1d02151b0c87b2587804cc72d6cbf05bc0adcd9f4bccaef38a4df66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ad004e76db91337d35f32cd96e8ea5c072448ce4ce185d0243e5c717a96bbe7`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. Prefix encoding strips the source zone and places the reported prefix width in one trailing byte. Invalid width is 255. The IPv6 fixture rejects appending the original zone before that width.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source reserves the unzoned address size plus one before delegating. Retaining the zone in the encoded prefix failed the literal control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `0ae4b3d9376b786b3526c6945925ad698b9e4e1628010a713a60966e6fdb87d8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
