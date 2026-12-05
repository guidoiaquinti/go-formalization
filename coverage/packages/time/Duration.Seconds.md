# Independent review of `time.Duration.Seconds`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `6f461745135191bf87953c383d7f601b39d65ff3b0c09eb44be29f5a013075dc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba82290870e85bd89e6b8e17d49ddb7d3cdd5f1e319d9a8189ee1a29cf8cd776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd11c4080a507d76ef11b7dac3d004925eed178208555da47272ef868dfaf686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4092402164d3be3034fb6c617e7caf27688ee0b0d2c0dee4a270e7574c0516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e658311072b90d97d098774a21be03f4a3f57618591ab6139f3d2aa63731d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e67ea2c74eebb13a129a03a7cde4d53da4477be40d4db8d5f1979d84c0e79a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b015103d992ab20bb606f8ddda763e75aa06f81a1d613687398606842530ec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726c6578693d92fcbd4ac1e2303fe7ebf60510cf50e74fe7c5c73cfa9713251c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac58c68b1b6991c0039cf8664a8034d4793b1cf7310f3a6674a200dc0d19573d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e441263439c1bd95091975cf510b4950402364428a03d13612a25dcb45c920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfdf3fdfa48ba1b73129abbf58409aff46f1e7043e7a032c4a2642d9907a6670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab20532bb954f4d7d44b9c1ae2be13395f1fc6a3181454ccb79fcbdf9527ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef4cdc862fcae6cd2fca4e7cdd3f36394d0fdd58d7dae8d82d8f8325d349eee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e8a5e621b5fa2a39308abeb986a445fc3a09754b4b016f61a1a1327e4a882f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc0268c922f8f9fe1dbc201184a8f42881427ea104880a6a25235c5832e41c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61167506af97753cb0b8d672e90ca3fbe9afe8640630b08918af21700f027d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc623b9276d78aaa175e6b13f80dacab6a60682e26ba2dd39e8adfc712439248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3426421bbbb651946307e52567b721a54891d0747aec2b207823332dba88637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575cd870e47f34e907eebf445d99203a39fe1c78c545381efbc29058b0eda228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c846d3346f3616c48f74d5406e0c5fac181a37bcf61cc91582838c1b9c17fd55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f572ae445d34a45b41bbdb3017feaad752fce21d56e63c6faf81f54086530c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0c3780083762e40bf83732d308a0795b4929f97569380a56cb8e66b0f93a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `440ac60d6ffab54da3f40a5b1c314c241624bc21b3cf9f10b758f910f4c891bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b257835ed26e39d2fe66561dbd640e4ba70d53b6d2543bd8268f51d9aeec33e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4933908d2d8036607362859f13bccd59897ada60ba1b5530a1a6c536f1c0116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20ebffd6bdc2f45cac3a23d1142191054aabd3b6d9933ae34775d16d6100755`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. Go splits the count into signed whole seconds and remainder before floating conversion and addition. The quotient, remainder and divisor are exactly representable in binary64 over the int64 domain. The theorem states the two-stage expression and the rational differential oracle checks exact rounding. At -814638300595526980 nanoseconds, converting the full input before dividing changes the binary64 result.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model splits the signed quotient and remainder by 1,000,000,000 before the binary64 operations. The literal control rejects dividing a single binary64 conversion of the entire input. The driver compares the exact raw float word. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9f29332e1a20f81bd3afc2c40b468f52f3913981bbab62eee050d1aefe35cd1a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
